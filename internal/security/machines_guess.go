package security

import (
	"slices"
	"strings"
)

// What kind of system a machine without an agent probably is. Nothing here is proof: a banner can be changed and a port can be used by
// anything, so every guess comes with its reason, and with how much it says.

// Kinds of systems.
const (
	SystemLinux         = "linux"
	SystemFreeBSD       = "freebsd"
	SystemWindows       = "windows"
	SystemNetworkDevice = "network_device"
	SystemPrinter       = "printer"
)

// How much a guess says.
const (
	GuessLikely   = "likely"
	GuessPossible = "possible"
)

// MachineGuess is a guess of the kind of system. Reason is a code that the consoles put into words, Detail what was read.
type MachineGuess struct {
	System    string `json:"system"`
	Certainty string `json:"certainty"`
	Reason    string `json:"reason"` // ssh_banner, http_title, ports, gateway
	Detail    string `json:"detail"`
}

// bannerSystems are parts of SSH identification strings that name the system. The first that fits wins.
var bannerSystems = []struct{ part, system string }{
	{"for_windows", SystemWindows}, {"freebsd", SystemFreeBSD}, {"debian", SystemLinux}, {"ubuntu", SystemLinux}, {"raspbian", SystemLinux},
	{"cisco", SystemNetworkDevice}, {"rosssh", SystemNetworkDevice}, {"comware", SystemNetworkDevice}, {"huawei", SystemNetworkDevice},
	{"arista", SystemNetworkDevice}, {"fortissh", SystemNetworkDevice},
}

var titleSystems = []struct{ part, system string }{
	{"proxmox", SystemLinux}, {"opnsense", SystemNetworkDevice}, {"pfsense", SystemNetworkDevice}, {"routeros", SystemNetworkDevice},
	{"fritz!box", SystemNetworkDevice}, {"openwrt", SystemNetworkDevice}, {"jetdirect", SystemPrinter}, {"laserjet", SystemPrinter},
}

// GuessSystem guesses from what was seen; nil = nothing says anything.
func GuessSystem(m *Machine) *MachineGuess {
	banner, title := strings.ToLower(m.Evidence.SSHBanner), strings.ToLower(m.Evidence.HTTPTitle)
	for _, b := range bannerSystems {
		if strings.Contains(banner, b.part) {
			return &MachineGuess{b.system, GuessLikely, "ssh_banner", m.Evidence.SSHBanner}
		}
	}
	for _, x := range titleSystems {
		if strings.Contains(title, x.part) {
			return &MachineGuess{x.system, GuessLikely, "http_title", m.Evidence.HTTPTitle}
		}
	}
	open := func(p int) bool { return slices.ContainsFunc(m.Ports, func(x MachinePort) bool { return x.Port == p }) }
	switch {
	case open(3389) && open(445):
		return &MachineGuess{SystemWindows, GuessLikely, "ports", "3389, 445"}
	case open(135) && open(445):
		return &MachineGuess{SystemWindows, GuessLikely, "ports", "135, 445"}
	case open(3389):
		return &MachineGuess{SystemWindows, GuessPossible, "ports", "3389"}
	case m.Gateway:
		return &MachineGuess{SystemNetworkDevice, GuessPossible, "gateway", ""}
	case open(9100) && open(631) && !open(22):
		return &MachineGuess{SystemPrinter, GuessLikely, "ports", "9100, 631"}
	case open(8006) && open(22):
		return &MachineGuess{SystemLinux, GuessPossible, "ports", "8006, 22"}
	case strings.Contains(banner, "dropbear"):
		return &MachineGuess{SystemNetworkDevice, GuessPossible, "ssh_banner", m.Evidence.SSHBanner} // small Linux systems, most of them routers
	case strings.Contains(banner, "openssh"):
		return &MachineGuess{SystemLinux, GuessPossible, "ssh_banner", m.Evidence.SSHBanner} // names no system, and most are Linux
	}
	return nil
}

// macVendors are prefixes of hypervisors, which their documentation names. The full list of the IEEE is not shipped: whether
// it may be passed on with openlog is not settled.
var macVendors = map[string]string{"52:54:00": "QEMU/KVM", "bc:24:11": "Proxmox", "00:50:56": "VMware", "00:0c:29": "VMware", "00:05:69": "VMware", "00:15:5d": "Hyper-V",
	"00:16:3e": "Xen", "08:00:27": "VirtualBox", "00:1c:42": "Parallels"}

// MACVendor names who a hardware address belongs to, where that is known: "random" for one that the machine made up itself.
func MACVendor(mac string) string {
	if len(mac) != 17 {
		return ""
	}
	if v := macVendors[mac[:8]]; v != "" {
		return v
	}
	if strings.Contains("26ae", mac[1:2]) {
		return "random"
	}
	return ""
}
