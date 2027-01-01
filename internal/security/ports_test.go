package security

import (
	"fmt"
	"slices"
	"testing"
)

func TestOpenPorts(t *testing.T) {
	var p portItems
	for _, x := range [][2]string{
		{"listening_port", `{"protocol":"tcp","address":"127.0.0.1","port":5432,"process_exe":"/usr/lib/postgresql/17/bin/postgres"}`},
		{"listening_port", `{"protocol":"tcp","address":"::1","port":25,"process_exe":"/usr/lib/postfix/sbin/master"}`},
		{"listening_port", `{"protocol":"udp","address":"127.0.0.53","port":53,"process_exe":"/usr/lib/systemd/systemd-resolved"}`},
		{"listening_port", `{"protocol":"tcp","address":"0.0.0.0","port":22,"process_exe":"/usr/sbin/sshd"}`},
		{"listening_port", `{"protocol":"tcp","address":"::","port":22,"process_exe":"/usr/sbin/sshd"}`},
		{"listening_port", `{"protocol":"udp","address":"0.0.0.0","port":68,"process_exe":"/usr/sbin/dhclient"}`},
		{"listening_port", `{"protocol":"udp","address":"0.0.0.0","port":43210,"process_exe":"/usr/sbin/named"}`},
		{"listening_port", `{"protocol":"tcp","address":"0.0.0.0","port":8080,"process_exe":"/usr/bin/docker-proxy"}`},
		{"listening_port", `{"protocol":"tcp","address":"10.0.0.5","port":9000}`},
		{"container", `{"image":"registry.example.com:5000/shop/api:1.2@sha256:aa","state":"running","ports":[{"ip":"0.0.0.0","private_port":80,"public_port":8080,"protocol":"tcp"},{"private_port":81,"protocol":"tcp"}]}`},
		{"container", `{"image":"redis:7","state":"running","ports":[{"ip":"127.0.0.1","private_port":6379,"public_port":6379,"protocol":"tcp"}]}`},
		{"container", `{"image":"old","state":"exited","ports":[{"ip":"0.0.0.0","private_port":1,"public_port":1,"protocol":"tcp"}]}`},
	} {
		p.add(x[0], x[1])
	}
	var got []string
	for _, o := range p.open() {
		got = append(got, fmt.Sprint(o.known("").label(o.Program), " ", o.Addresses))
	}
	want := []string{"tcp 22 by /usr/sbin/sshd [0.0.0.0 ::]", "tcp 8080 by a container of registry.example.com:5000/shop/api [0.0.0.0]", "tcp 9000 by an unknown program [10.0.0.5]"}
	if !slices.Equal(got, want) {
		t.Errorf("%q\nwant %q", got, want)
	}
	// A port that a program takes anew at every start is the same one.
	a, b := OpenPort{Protocol: "tcp", Port: 41234, Program: "/usr/sbin/rpc.statd"}, OpenPort{Protocol: "tcp", Port: 39999, Program: "/usr/sbin/rpc.statd"}
	if a.known("") != b.known("") || a.known("").label(a.Program) != "tcp above 32767 by /usr/sbin/rpc.statd" {
		t.Errorf("%+v %+v", a.known(""), b.known(""))
	}
}

func TestStableProgram(t *testing.T) {
	for _, tc := range [][2]string{
		{"/usr/lib/postgresql/16/bin/postgres", "/usr/lib/postgresql/17/bin/postgres"},
		{"/usr/bin/python3.11", "/usr/bin/python3.12"},
		{"/srv/app/releases/20270101120000/server", "/srv/app/releases/20270102090000/server"},
	} {
		if stableProgram(tc[0]) != stableProgram(tc[1]) {
			t.Errorf("%s and %s are two programs", tc[0], tc[1])
		}
	}
	if stableProgram("/tmp/x1") == stableProgram("/tmp/x2") || stableProgram("/usr/bin/nc") == stableProgram("/usr/bin/ncat") {
		t.Error("two programs are one")
	}
}
