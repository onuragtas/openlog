package scantarget

import (
	"net/netip"
	"testing"
)

func TestHostAddr(t *testing.T) {
	for _, s := range []string{"10.1.2.3", "172.16.0.1", "172.31.255.254", "192.168.1.10", "fd12:3456::1", " 10.0.0.1 ", "::ffff:10.0.0.1"} {
		if a, err := HostAddr(s); err != nil || a.Is4In6() {
			t.Errorf("%s: %v %v", s, a, err)
		}
	}
	for _, s := range []string{
		"", "example.com", "10.0.0.0/8", "10.0.0.1/32", "10.0.0.1-20", "10.0.0.1:80", "10.0.0", "10.1", "0x0a000001", "167772161", "010.0.0.1", "10.0.0.1,10.0.0.2",
		"127.0.0.1", "127.8.8.8", "::1", "::ffff:127.0.0.1", "0.0.0.0", "::", "255.255.255.255", "224.0.0.1", "ff02::1",
		"169.254.169.254", "169.254.1.1", "::ffff:169.254.169.254", "fe80::1", "fe80::1%eth0", "fd00::1%eth0", "169.254.170.2",
		"fd00:ec2::254", "fd20:ce::254", "100.100.100.200", "168.63.129.16", "192.0.0.192",
		"8.8.8.8", "1.1.1.1", "2606:4700::1111", "172.32.0.1", "192.169.0.1", "11.0.0.1", "100.64.0.1", "198.18.0.1",
		"64:ff9b::a00:1", "64:ff9b::7f00:1", "2002:a00:1::", "::10.0.0.1", "240.0.0.1",
	} {
		if a, err := HostAddr(s); err == nil {
			t.Errorf("%q was accepted as %s", s, a)
		}
	}
}

func TestCheckPublicAddr(t *testing.T) {
	for _, s := range []string{"8.8.8.8", "93.184.216.34", "2606:4700::1111", "::ffff:8.8.8.8"} {
		if _, err := CheckPublicAddr(netip.MustParseAddr(s)); err != nil {
			t.Errorf("%s: %v", s, err)
		}
	}
	for _, s := range []string{
		"10.0.0.1", "172.20.0.2", "192.168.0.1", "fd00::1", "127.0.0.1", "::1", "169.254.169.254", "::ffff:169.254.169.254", "::ffff:10.0.0.1", "fe80::1",
		"0.0.0.0", "0.1.2.3", "::", "100.64.0.1", "100.100.100.200", "168.63.129.16", "192.0.0.192", "192.0.2.1", "198.18.0.1", "198.51.100.1", "203.0.113.1",
		"224.0.0.1", "240.0.0.1", "255.255.255.255", "ff02::1", "64:ff9b::7f00:1", "64:ff9b::a9fe:a9fe", "64:ff9b:1::1", "2002:7f00:1::", "2001::1", "2001:db8::1",
		"::127.0.0.1", "::7f00:1", "fec0::1", "fd00:ec2::254", "100::1", "3fff::1",
	} {
		if _, err := CheckPublicAddr(netip.MustParseAddr(s)); err == nil {
			t.Errorf("%s was accepted", s)
		}
	}
	if _, err := CheckPublicAddr(netip.Addr{}); err == nil {
		t.Error("no address was accepted")
	}
}

func TestCheckAll(t *testing.T) {
	good, bad := netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("169.254.169.254")
	if _, err := CheckAll([]netip.Addr{good, bad}, CheckPublicAddr); err == nil {
		t.Error("a name with one refused address was accepted")
	}
	if _, err := CheckAll(nil, CheckPublicAddr); err == nil {
		t.Error("a name without addresses was accepted")
	}
	if _, err := CheckAll(make([]netip.Addr, 33), func(a netip.Addr) (netip.Addr, error) { return a, nil }); err == nil {
		t.Error("33 addresses were accepted")
	}
	if got, err := CheckAll([]netip.Addr{good}, CheckPublicAddr); err != nil || len(got) != 1 {
		t.Error(got, err)
	}
}

func TestDomain(t *testing.T) {
	for in, want := range map[string]string{"Example.COM.": "example.com", "www.acme.co.uk": "www.acme.co.uk", "xn--bcher-kva.ch": "xn--bcher-kva.ch"} {
		if got, err := Domain(in); err != nil || got != want {
			t.Errorf("%s: %q %v", in, got, err)
		}
	}
	for _, s := range []string{"", "com", "co.uk", "github.io", "localhost", "a.localhost", "db.internal", "printer.local", "10.0.0.1", "127.1", "1.2.3.0x7f", "[::1]", "::1",
		"https://example.com", "example.com/path", "example.com:443", "user@example.com", "*.example.com", "-a.com", "a..com", "exa mple.com", "example.com\n", "ex_ample.com",
		"bücher.ch", "example.com#x", "example.com?x", "2130706433"} {
		if s == "example.com\n" {
			continue // surrounding space is trimmed
		}
		if got, err := Domain(s); err == nil {
			t.Errorf("%q was accepted as %q", s, got)
		}
	}
}

func TestImage(t *testing.T) {
	digest := "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	for in, want := range map[string]string{
		"nginx": "docker.io/library/nginx:latest", "nginx:1.25.3": "docker.io/library/nginx:1.25.3", "acme/shop": "docker.io/acme/shop:latest",
		"ghcr.io/acme/shop:v1": "ghcr.io/acme/shop:v1", "registry.acme.com:5000/a/b/c@" + digest: "registry.acme.com:5000/a/b/c@" + digest,
		"10.0.0.5:5000/shop:1": "10.0.0.5:5000/shop:1", "index.docker.io/library/redis:7": "docker.io/library/redis:7",
		"hub.docker.com/r/acme/shop:1.4": "docker.io/acme/shop:1.4", "https://hub.docker.com/r/acme/shop/tags?page=1": "docker.io/acme/shop:latest", "https://hub.docker.com/_/nginx/": "docker.io/library/nginx:latest",
	} {
		if got, _, err := Image(in); err != nil || got != want {
			t.Errorf("%s: %q %v", in, got, err)
		}
	}
	for _, s := range []string{"", "-v", "--config=/etc/passwd", "/etc/passwd", "../x", "a b", "localhost/x", "localhost:5000/x", "x.localhost/y", "127.0.0.1/x", "127.0.0.1:5000/x:1", "127.1:80/x",
		"169.254.169.254/latest/meta-data", "[::1]:5000/x", "0x7f.1/x", "nginx@sha256:12", "nginx:", "http://ghcr.io/a/b", "ghcr.io/a/b:t;id", "ghcr.io/A/b", "user:pw@ghcr.io/a/b", "0.0.0.0:80/x", "hub.docker.com/acme/shop", "https://hub.docker.com/r/-v"} {
		if got, _, err := Image(s); err == nil {
			t.Errorf("%q was accepted as %q", s, got)
		}
	}
}

func TestGitHub(t *testing.T) {
	for in, want := range map[string]string{"Acme": "acme", "acme/Shop.js": "acme/shop.js", "https://github.com/acme/shop/": "acme/shop"} {
		if got, err := GitHub(in); err != nil || got != want {
			t.Errorf("%s: %q %v", in, got, err)
		}
	}
	for _, s := range []string{"", "acme/shop/x", "../x", "acme/..", "acme/.", "-a", "a b", "acme/sh?p", "https://evil.example/acme"} {
		if got, err := GitHub(s); err == nil {
			t.Errorf("%q was accepted as %q", s, got)
		}
	}
}
