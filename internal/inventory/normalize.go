package inventory

import (
	"encoding/json"
	"net/netip"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// What counts as the same item. A snapshot is a sample of a running machine, so most of what differs between two of them
// is the machine running: process ids, counters, who is logged in. Each category lists the fields that are configuration,
// and only those are compared and stored; a field nobody listed can never make noise.

// Categories are the inventory categories whose changes are recorded.
//
// "process" is not one of them. What runs at the moment of an hourly sample is chance: every cron job and every shell
// would be a change. What a new daemon leaves behind (its unit, its port, its user, its package) is recorded.
var Categories = []string{"container", "discovered_service", "hardware", "kernel_module", "launchd_service", "listening_port",
	"mount", "network_interface", "os", "package", "systemd_unit", "user", "windows_service"}

// item is one inventory item reduced to what is compared.
type item struct {
	key  string
	data map[string]any
	// unsure are fields the agent could not read this time. A field that is unsure on either side is not compared.
	unsure []string
	// group collects items that stand for one another: see cancelMoves.
	group string
	// anyInGroup: one member of the group in both snapshots is enough for all of them to be the same.
	anyInGroup bool
	// silent items exist, so that their key is not new when something else takes it, and are never a change themselves.
	silent bool
}

// normalize returns the comparable form of an item, or false when changes to it are not worth recording.
func normalize(category, key, data string) (item, bool) {
	var raw map[string]any
	if json.Unmarshal([]byte(data), &raw) != nil {
		return item{}, false
	}
	it := item{key: key}
	switch category {
	case "os":
		it.data = pick(raw, "id", "name", "version_id", "pretty_name", "kernel_release", "kernel_version", "arch", "hostname")
	case "hardware":
		if key == "memory" { // balloon drivers and kernel updates move the total
			return item{}, false
		}
		it.data = pick(raw, "vendor", "model", "logical_cores", "physical_cores", "sockets",
			"sys_vendor", "product_name", "product_version", "bios_vendor", "bios_version")
	case "kernel_module":
		it.data = pick(raw, "name")
	case "package":
		it.data = pick(raw, "manager", "name", "version", "arch")
	case "user":
		it.data = pick(raw, "name", "uid", "gid", "home", "shell")
	case "systemd_unit":
		return normalizeUnit(it, raw)
	case "launchd_service":
		if str(raw, "path") == "" { // a running application, not an installed job
			return item{}, false
		}
		it.data = pick(raw, "label", "program", "path", "domain")
	case "windows_service":
		it.data = pick(raw, "name", "start_type", "binary_path", "account")
	case "listening_port":
		return normalizePort(it, raw)
	case "network_interface":
		return normalizeInterface(it, raw)
	case "mount":
		return normalizeMount(it, raw)
	case "container":
		return normalizeContainer(it, raw)
	case "discovered_service":
		it.data = pick(raw, "rule_id", "name", "instance", "version", "packages")
		// The instance names the process or its package, whichever was there, so a restart can rename it.
		it.group = str(raw, "rule_id")
	default:
		return item{}, false
	}
	return it, true
}

func normalizeUnit(it item, raw map[string]any) (item, bool) {
	p := str(raw, "path")
	// Units without a file of their own (sessions, transient units, instances of a template such as user@1000) exist
	// while something runs. /run is where systemd's generators write.
	if p == "" || path.Base(p) != it.key || strings.HasPrefix(p, "/run/") {
		return item{}, false
	}
	it.data = pick(raw, "name", "type", "path", "enabled_state", "exec_start")
	if str(raw, "enabled_state") == "unknown" { // the file could not be read
		it.unsure = []string{"enabled_state", "exec_start"}
	}
	return it, true
}

// ephemeralPort is where the kernel hands out ports nobody asked for by number (net.ipv4.ip_local_port_range).
const ephemeralPort = 32768

func normalizePort(it item, raw map[string]any) (item, bool) {
	it.data = pick(raw, "protocol", "address", "port", "process_name", "process_exe")
	exe := str(raw, "process_exe")
	if exe == "" { // the owner could not be read, or exited in between
		it.unsure = append(it.unsure, "process_exe")
	}
	// The name follows the executable, and threads rename themselves.
	it.unsure = append(it.unsure, "process_name")
	if port, _ := raw["port"].(float64); port >= ephemeralPort {
		it.group = strings.Join([]string{str(raw, "protocol"), str(raw, "address"), exe}, "\x00")
		// A resolver holds a changing number of high UDP ports. One that had any still has "some".
		it.anyInGroup = str(raw, "protocol") == "udp"
	}
	return it, true
}

// ephemeralInterface matches the host side of container and virtual machine networks.
var ephemeralInterface = regexp.MustCompile(`^(veth|cali|lxc|lxd|cilium|flannel|cni|tap|vnet|tunl|vxlan|azv|eni[0-9a-f]{8}|br-[0-9a-f]{12})`)

func normalizeInterface(it item, raw map[string]any) (item, bool) {
	if ephemeralInterface.MatchString(it.key) {
		return item{}, false
	}
	it.data = pick(raw, "name", "mac", "mtu")
	addrs := []string{}
	list, _ := raw["addresses"].([]any)
	for _, a := range list {
		s, _ := a.(string)
		p, err := netip.ParsePrefix(s)
		if err != nil || p.Addr().IsLinkLocalUnicast() {
			continue
		}
		// Privacy extensions change the address of a machine every day and leave its network alone.
		if p.Addr().Is6() {
			s = p.Masked().String()
		}
		if !slices.Contains(addrs, s) {
			addrs = append(addrs, s)
		}
	}
	sort.Strings(addrs)
	it.data["addresses"] = addrs
	return it, true
}

var (
	// ephemeralMounts are directories whose mounts follow containers, sessions and packages.
	ephemeralMounts = []string{"/run", "/proc", "/sys", "/dev", "/snap", "/var/snap", "/var/lib/docker", "/var/lib/containerd",
		"/var/lib/containers", "/var/lib/kubelet", "/var/lib/lxcfs", "/var/lib/lxd", "/tmp/.mount_"}
	// autofs takes turns with what it mounts on the same directory.
	ephemeralFS = map[string]bool{"autofs": true, "overlay": true, "nsfs": true, "squashfs": true}
	mountFlags  = map[string]bool{"ro": true, "noexec": true, "nosuid": true, "nodev": true}
)

func normalizeMount(it item, raw map[string]any) (item, bool) {
	for _, p := range ephemeralMounts {
		if it.key == p || strings.HasPrefix(it.key, p+"/") || strings.HasSuffix(p, "_") && strings.HasPrefix(it.key, p) {
			return item{}, false
		}
	}
	it.data = pick(raw, "mountpoint", "device", "fs_type")
	flags := []string{}
	for _, o := range strings.Split(str(raw, "options"), ",") {
		if mountFlags[o] && !slices.Contains(flags, o) {
			flags = append(flags, o)
		}
	}
	sort.Strings(flags)
	it.data["flags"] = flags
	it.silent = ephemeralFS[str(raw, "fs_type")]
	return it, true
}

// dockerName matches the names Docker makes up (adjective_surname), which are new for every container.
var dockerName = regexp.MustCompile(`^[a-z]+_[a-z]+[0-9]?$`)

// normalizeContainer names a container by its role instead of its id: a redeploy replaces the container and keeps the role.
func normalizeContainer(it item, raw map[string]any) (item, bool) {
	name, image := strings.TrimPrefix(str(raw, "name"), "/"), str(raw, "image")
	labels, _ := raw["labels"].(map[string]any)
	// Kubernetes has an inventory of its own, and pods come and go.
	if strings.HasPrefix(name, "k8s_") || str(labels, "io.kubernetes.pod.name") != "" || strings.EqualFold(str(labels, "com.docker.compose.oneoff"), "true") {
		return item{}, false
	}
	switch project, service := str(labels, "com.docker.compose.project"), str(labels, "com.docker.compose.service"); {
	case project != "" && service != "":
		it.key = project + "/" + service
	case name == "" || dockerName.MatchString(name):
		if image == "" {
			return item{}, false
		}
		it.key = image
	default:
		it.key = name
	}
	ports := []string{}
	list, _ := raw["ports"].([]any)
	for _, p := range list {
		m, _ := p.(map[string]any)
		public, _ := m["public_port"].(float64)
		if public == 0 || public >= ephemeralPort { // not published, or on a port picked at random
			continue
		}
		private, _ := m["private_port"].(float64)
		s := str(m, "ip") + ":" + strconv.Itoa(int(public)) + "->" + strconv.Itoa(int(private)) + "/" + str(m, "protocol")
		if !slices.Contains(ports, s) {
			ports = append(ports, s)
		}
	}
	sort.Strings(ports)
	it.data = map[string]any{"name": it.key, "image": image, "image_id": str(raw, "image_id"), "ports": ports}
	return it, true
}

func pick(raw map[string]any, fields ...string) map[string]any {
	out := make(map[string]any, len(fields))
	for _, f := range fields {
		if v, ok := raw[f]; ok {
			out[f] = v
		}
	}
	return out
}

func str(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}
