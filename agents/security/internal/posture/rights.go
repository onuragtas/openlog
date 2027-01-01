package posture

import (
	"context"
	"encoding/json"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// rightsAge: a container that has run for less is a job, and is over before anybody can act on it.
const rightsAge = 10 * time.Minute

// escapeCaps are the capabilities with which a process in a container gets to the host.
var escapeCaps = []string{"ALL", "SYS_ADMIN", "SYS_MODULE", "SYS_PTRACE", "SYS_RAWIO", "DAC_READ_SEARCH", "BPF"}

// hostDirs are directories of the host with which who can write to them has the host. A directory of an application below /etc or /root is not one.
var hostDirs = regexp.MustCompile(`^/(?:|etc|root|boot|usr|bin|sbin|lib|lib64|home|proc|sys|dev|var|run|var/run|var/lib|var/lib/docker|var/lib/containerd|var/lib/kubelet|var/spool|usr/(?:bin|sbin|lib|local|local/bin|local/sbin)|etc/(?:passwd|shadow|group|gshadow|sudoers|crontab|ld\.so\.preload)|(?:etc/(?:cron[a-z.]*|systemd|ssh|pam\.d|sudoers\.d|profile\.d|init\.d|ld\.so\.conf\.d)|boot|proc|sys|lib/systemd|usr/lib/systemd|var/spool/cron|root/\.ssh|home/[^/]+/\.ssh)(?:/.*)?)$`)

// harmlessMounts are files and directories of the host that images are told to mount, and that give nothing away when they are read.
var harmlessMounts = regexp.MustCompile(`^/(?:etc/(?:localtime|timezone|hosts|hostname|resolv\.conf|ssl/certs(?:/.*)?|pki/ca-trust(?:/.*)?|letsencrypt(?:/.*)?|nginx(?:/.*)?|machine-id)|sys/fs/cgroup|dev/shm|dev/log)$`)

var runtimeSockets = regexp.MustCompile(`/(?:docker|containerd|podman|crio|cri-dockerd)\.sock$`)

// generatedName is a name Docker made up. Such a container has another one each time it is started, and is called by its image.
var generatedName = regexp.MustCompile(`^[a-z]+_[a-z]+\d?$`)

type dockerMount struct {
	Source, Destination, Name string
	RW                        bool
}

// dockerConfig reads what Docker wrote down about a container. Both files are Docker's own; its socket is not asked, because whoever may ask it is root.
func (h *Host) dockerConfig(id string) (mounts []dockerMount, host dockerHost, ok bool) {
	dir := path.Join(h.dockerRoot(), "containers", id)
	a, err1 := readPlain(h.abs(path.Join(dir, "config.v2.json")), 8<<20)
	b, err2 := readPlain(h.abs(path.Join(dir, "hostconfig.json")), 8<<20)
	var cfg struct{ MountPoints map[string]dockerMount }
	if err1 != nil || err2 != nil || json.Unmarshal(a, &cfg) != nil || json.Unmarshal(b, &host) != nil {
		return nil, host, false
	}
	for _, m := range cfg.MountPoints {
		if m.Source == "" && m.Name != "" {
			m.Source = path.Join(h.dockerRoot(), "volumes", m.Name, "_data")
		}
		mounts = append(mounts, m)
	}
	slices.SortFunc(mounts, func(a, b dockerMount) int { return strings.Compare(a.Destination, b.Destination) })
	return mounts, host, true
}

type dockerHost struct {
	Privileged                       bool
	CapAdd                           []string
	NetworkMode, PidMode, UsernsMode string
	Devices                          []struct{ PathOnHost string }
}

// containerRights reports containers out of which a way leads to the host: whoever breaks into the program in them has the whole machine.
func (h *Host) containerRights(_ context.Context, r *result) error {
	procs, err := h.procs()
	if err != nil {
		return err
	}
	others := 0
	for _, c := range sorted(h.containers(procs)) {
		if !c.portsKnown || strings.HasPrefix(c.name, "k8s_") {
			others++
			continue
		}
		if !c.started.IsZero() && h.now().Sub(c.started) < rightsAge {
			continue
		}
		mounts, host, ok := h.dockerConfig(c.id)
		if !ok {
			continue // it was removed meanwhile
		}
		object := c.name
		if generatedName.MatchString(object) && c.image != "" {
			object = "container of " + c.image
		}
		escape := func(reason, format string, args ...any) {
			r.add(sensorevent.StateContainerEscape, object, reason, "container "+c.name+" ("+c.image+") "+format, args...)
		}
		if host.Privileged {
			escape("privileged", "runs with --privileged: every device and capability of the host is its own")
		}
		for _, m := range mounts {
			src := path.Clean("/" + strings.TrimPrefix(m.Source, "/host_mnt"))
			switch {
			case runtimeSockets.MatchString(src):
				escape("container runtime socket", "has %s: who can talk to it starts containers that own the host, read-only or not", src)
			case (src == "/run" || src == "/var/run") && h.exists("/run/docker.sock"):
				escape("container runtime socket", "has %s, with the socket of Docker in it: who can talk to it starts containers that own the host, read-only or not", src)
			case harmlessMounts.MatchString(src) || !hostDirs.MatchString(src) || strings.HasPrefix(src, path.Join(h.dockerRoot(), "volumes")+"/"):
			case m.RW:
				escape("host directory "+src, "can write to %s of the host", src)
			case src == "/" || src == "/etc" || src == "/root" || src == "/home":
				r.add(sensorevent.StateContainerWide, object, "reads "+src, "container %s (%s) can read %s of the host, with the passwords and keys in it", c.name, c.image, src)
			}
		}
		if !host.Privileged {
			for _, k := range host.CapAdd {
				if k = strings.TrimPrefix(strings.ToUpper(k), "CAP_"); slices.Contains(escapeCaps, k) {
					escape("capability "+k, "has the capability %s, with which the host can be reached", k)
				}
			}
			for _, d := range host.Devices {
				if strings.HasPrefix(d.PathOnHost, "/dev/sd") || strings.HasPrefix(d.PathOnHost, "/dev/nvme") || strings.HasPrefix(d.PathOnHost, "/dev/vd") || d.PathOnHost == "/dev/mem" || d.PathOnHost == "/dev/kmsg" {
					escape("device "+d.PathOnHost, "has the device %s of the host", d.PathOnHost)
				}
			}
			if host.PidMode == "host" {
				r.add(sensorevent.StateContainerWide, object, "processes", "container %s (%s) sees the processes of the host (--pid host)", c.name, c.image)
			}
			if host.NetworkMode == "host" {
				r.add(sensorevent.StateContainerWide, object, "network", "container %s (%s) uses the network of the host (--network host): what listens on 127.0.0.1 is open to it", c.name, c.image)
			}
		}
	}
	if others > 0 {
		r.note("%d containers were not started by Docker itself, and what they may do is not known", others)
	}
	return nil
}

// MountSources returns the directories of the host that containers have at a place.
func (h *Host) MountSources(destination string) []string {
	procs, err := h.procs()
	if err != nil {
		return nil
	}
	var out []string
	for _, c := range sorted(h.containers(procs)) {
		mounts, _, _ := h.dockerConfig(c.id)
		for _, m := range mounts {
			if m.Destination == destination && path.IsAbs(m.Source) && !slices.Contains(out, m.Source) {
				out = append(out, m.Source)
			}
		}
	}
	return out
}

// ContainerLines describes the containers that run, one line each.
func (h *Host) ContainerLines() []string {
	procs, err := h.procs()
	if err != nil {
		return nil
	}
	var out []string
	for _, c := range sorted(h.containers(procs)) {
		l := c.name + " " + c.image + " first process " + strconv.Itoa(c.pid)
		if !c.started.IsZero() {
			l += ", since " + c.started.UTC().Format(time.DateTime)
		}
		out = append(out, l)
	}
	return out
}
