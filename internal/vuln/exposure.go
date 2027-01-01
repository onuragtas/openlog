package vuln

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"

	"github.com/onuragtas/openlog/internal/inventory"
)

// Is the vulnerable package in use on this host, and can the network reach it?
//
// The inventory answers this for some packages and not for others. It ties a package to a process by name
// (inventory.PackageRunsExe) or through a discovered service. It never sees which libraries a process has loaded, so for
// openssl or glibc the honest answer is "unknown". "No" is given only where the inventory shows it: a kernel that is
// installed and not booted, or a running program none of whose ports is open to the network.

// hostProcess is a process item: all instances of one executable.
type hostProcess struct {
	Exe         string `json:"exe"`
	PIDs        []int  `json:"pids"`
	ContainerID string `json:"container_id"`
}

// onHost reports whether the executable is certainly the host's own. A process in a container has the path it has in the
// container's image, and the host's package of that name is another one.
func (p hostProcess) onHost() bool { return p.Exe != "" && p.ContainerID == "" }

type hostPort struct {
	Protocol string `json:"protocol"`
	Address  string `json:"address"`
	Port     int    `json:"port"`
	Exe      string `json:"process_exe"`
}

type hostService struct {
	PIDs         []int    `json:"pids"`
	Packages     []string `json:"packages"`
	ContainerIDs []string `json:"container_ids"`
}

// runtimeFacts is what one snapshot says about what runs on a host.
type runtimeFacts struct {
	kernel    string
	processes []hostProcess
	ports     []hostPort
	services  []hostService
}

// add takes one inventory item; categories it has no use for are ignored.
func (f *runtimeFacts) add(category, data string) {
	switch category {
	case "process":
		var p hostProcess
		if json.Unmarshal([]byte(data), &p) == nil {
			f.processes = append(f.processes, p)
		}
	case "listening_port":
		var p hostPort
		if json.Unmarshal([]byte(data), &p) == nil {
			f.ports = append(f.ports, p)
		}
	case "discovered_service":
		var s hostService
		if json.Unmarshal([]byte(data), &s) == nil {
			f.services = append(f.services, s)
		}
	}
}

// Exposure is the answer for one package, with what it rests on.
type Exposure struct {
	Running  string
	Exposed  string
	Evidence string
}

// kernelImage matches the packages of one kernel build. Metapackages (linux-image-amd64) have no release in their name.
var kernelImage = regexp.MustCompile(`^linux-image-(?:unsigned-)?([0-9].*)$`)

// maxEvidence bounds the addresses named as evidence.
const maxEvidence = 3

// boots reports whether the package is the image of the running kernel.
func (f *runtimeFacts) boots(pkg InstalledPackage) bool {
	m := kernelImage.FindStringSubmatch(pkg.Name)
	return m != nil && f.kernel != "" && m[1] == f.kernel
}

func (f *runtimeFacts) exposure(pkg InstalledPackage) Exposure {
	if m := kernelImage.FindStringSubmatch(pkg.Name); m != nil && f.kernel != "" {
		if m[1] == f.kernel {
			// Whether the network reaches the flaw depends on the flaw.
			return Exposure{Yes, Unknown, "kernel " + f.kernel}
		}
		return Exposure{No, No, "running kernel: " + f.kernel}
	}
	if pkg.Manager == "rpm" && (pkg.Name == "kernel" || pkg.Name == "kernel-core") && f.kernel != "" &&
		(f.kernel == pkg.Version || strings.HasPrefix(f.kernel, pkg.Version+".")) {
		return Exposure{Yes, Unknown, "kernel " + f.kernel}
	}

	exes := f.executablesOf(pkg.Name)
	if len(exes) == 0 {
		return Exposure{Running: Unknown, Exposed: Unknown}
	}
	e := Exposure{Running: Yes, Exposed: Unknown, Evidence: strings.Join(exes[:min(len(exes), maxEvidence)], ", ")}
	var open []string
	certain := len(f.ports) > 0 // no ports at all is a collector that failed
	for _, p := range f.ports {
		if loopback(p.Address) {
			continue
		}
		// A high UDP port is mostly the near end of a question sent out, which looks the same as a server's.
		client := p.Protocol == "udp" && p.Port >= 32768
		switch {
		case slices.Contains(exes, p.Exe) && !client:
			open = append(open, fmt.Sprintf("%s:%d/%s", bracket(p.Address), p.Port, p.Protocol))
		case slices.Contains(exes, p.Exe), p.Exe == "" && !client, activator(p.Exe):
			certain = false
		}
	}
	switch {
	case len(open) > 0:
		e.Exposed = Yes
		e.Evidence += " → " + strings.Join(open[:min(len(open), maxEvidence)], ", ")
	case certain:
		e.Exposed = No
	}
	return e
}

// executablesOf lists the running executables that are certainly the package's.
func (f *runtimeFacts) executablesOf(pkg string) []string {
	var out []string
	add := func(exe string) {
		if !slices.Contains(out, exe) {
			out = append(out, exe)
		}
	}
	for _, p := range f.processes {
		if p.onHost() && inventory.PackageRunsExe(pkg, p.Exe) {
			add(p.Exe)
		}
	}
	for _, s := range f.services {
		if len(s.ContainerIDs) > 0 || !slices.Contains(s.Packages, pkg) {
			continue
		}
		for _, p := range f.processes {
			// The service can also run from /usr/local while the package lies unused next to it.
			if p.onHost() && inventory.InSystemDir(p.Exe) && slices.ContainsFunc(p.PIDs, func(pid int) bool { return slices.Contains(s.PIDs, pid) }) {
				add(p.Exe)
			}
		}
	}
	slices.Sort(out)
	return out
}

// activator reports programs that hold a socket for another one, which then shows no port of its own (ssh.socket).
func activator(exe string) bool {
	name := exe[strings.LastIndexByte(exe, '/')+1:]
	return name == "systemd" || name == "init" || name == "xinetd" || name == "inetd"
}

func loopback(address string) bool {
	a, err := netip.ParseAddr(address)
	return err == nil && a.Unmap().IsLoopback()
}

func bracket(address string) string {
	if strings.Contains(address, ":") {
		return "[" + address + "]"
	}
	return address
}

// worstExposure is the answer for a source package, from those of the packages built from it: it runs when one of them does,
// and "no" needs all of them to say so.
func worstExposure(all []Exposure) Exposure {
	worst := func(answer func(Exposure) string) string {
		out := No
		for _, e := range all {
			switch answer(e) {
			case Yes:
				return Yes
			case No:
			default:
				out = Unknown
			}
		}
		return out
	}
	if len(all) == 0 {
		return Exposure{Running: Unknown, Exposed: Unknown}
	}
	out := Exposure{Running: worst(func(e Exposure) string { return e.Running }), Exposed: worst(func(e Exposure) string { return e.Exposed })}
	for _, e := range all {
		if e.Evidence != "" && e.Running == out.Running && (out.Evidence == "" || e.Exposed == Yes) {
			out.Evidence = e.Evidence
		}
	}
	return out
}
