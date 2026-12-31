package vuln

import "testing"

func TestExposure(t *testing.T) {
	type in = [2]string
	proc := func(exe, pids, container string) in {
		return in{"process", `{"exe":"` + exe + `","pids":[` + pids + `],"container_id":"` + container + `"}`}
	}
	port := func(proto, addr, num, exe string) in {
		return in{"listening_port", `{"protocol":"` + proto + `","address":"` + addr + `","port":` + num + `,"process_exe":"` + exe + `"}`}
	}
	const nginx = "/usr/sbin/nginx"
	local := port("tcp", "127.0.0.1", "80", nginx)
	for _, c := range []struct {
		name, pkg        string
		facts            []in
		running, exposed string
	}{
		{"open to the network", "nginx", []in{proc(nginx, "1", ""), port("tcp", "0.0.0.0", "443", nginx)}, Yes, Yes},
		{"open on IPv6", "nginx", []in{proc(nginx, "1", ""), port("tcp", "::", "443", nginx)}, Yes, Yes},
		{"loopback only", "nginx", []in{proc(nginx, "1", ""), local, port("tcp", "::1", "80", nginx), port("tcp", "::ffff:127.0.0.1", "81", nginx)}, Yes, No},
		{"no port of its own", "nginx", []in{proc(nginx, "1", ""), port("tcp", "0.0.0.0", "22", "/usr/sbin/sshd")}, Yes, No},
		{"ports not collected", "nginx", []in{proc(nginx, "1", "")}, Yes, Unknown},
		{"an open port nobody could be named for", "nginx", []in{proc(nginx, "1", ""), local, port("tcp", "0.0.0.0", "443", "")}, Yes, Unknown},
		{"systemd may hold the port for it", "openssh-server", []in{proc("/usr/sbin/sshd", "1", ""), port("tcp", "0.0.0.0", "22", "/usr/lib/systemd/systemd")}, Yes, Unknown},
		{"a high UDP port says nothing", "chrony", []in{proc("/usr/sbin/chronyd", "1", ""), port("udp", "0.0.0.0", "51000", "/usr/sbin/chronyd")}, Yes, Unknown},
		{"in a container it is the image's nginx", "nginx", []in{proc(nginx, "1", "abc"), port("tcp", "0.0.0.0", "443", nginx)}, Unknown, Unknown},
		{"another nginx", "nginx", []in{proc("/usr/local/sbin/nginx", "1", ""), local}, Unknown, Unknown},
		{"not seen running is not \"no\"", "nginx", []in{proc("/usr/bin/bash", "1", ""), local}, Unknown, Unknown},
		{"a library", "openssl", []in{proc(nginx, "1", ""), port("tcp", "0.0.0.0", "443", nginx)}, Unknown, Unknown},
		{"through a discovered service", "odd-name", []in{{"discovered_service", `{"pids":[7],"packages":["odd-name"],"container_ids":[]}`}, proc("/usr/sbin/oddd", "7", ""), port("tcp", "192.0.2.1", "9", "/usr/sbin/oddd")}, Yes, Yes},
		{"a service in a container", "odd-name", []in{{"discovered_service", `{"pids":[7],"packages":["odd-name"],"container_ids":["c"]}`}, proc("/usr/sbin/oddd", "7", "")}, Unknown, Unknown},
		{"the booted kernel", "linux-image-6.1.0-18-amd64", nil, Yes, Unknown},
		{"another kernel", "linux-image-6.1.0-17-amd64", nil, No, No},
		{"the kernel's metapackage", "linux-image-amd64", nil, Unknown, Unknown},
		{"nothing collected", "nginx", nil, Unknown, Unknown},
	} {
		f := runtimeFacts{kernel: "6.1.0-18-amd64"}
		for _, i := range c.facts {
			f.add(i[0], i[1])
		}
		got := f.exposure(InstalledPackage{Manager: "dpkg", Name: c.pkg, Version: "1"})
		if got.Running != c.running || got.Exposed != c.exposed || (got.Running != Unknown) != (got.Evidence != "") {
			t.Errorf("%s: %+v, want running %s, exposed %s", c.name, got, c.running, c.exposed)
		}
	}
}
