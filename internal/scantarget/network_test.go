package scantarget

import (
	"errors"
	"testing"
)

func TestNetwork(t *testing.T) {
	for in, want := range map[string]string{"10.0.4.7/24": "10.0.4.0/24", " 192.168.0.0/22 ": "192.168.0.0/22", "172.16.1.1/32": "172.16.1.1/32",
		"10.0.0.0/21": "", "192.0.2.0/24": "", "8.8.8.0/24": "", "100.64.0.0/24": "", "169.254.169.0/24": "", "127.0.0.0/24": "", "172.32.0.0/24": "", "fd00::/120": "", "10.0.0.1": "", "": "", "0.0.0.0/0": "",
		"::ffff:10.0.0.0/120": ""} {
		p, err := Network(in)
		if (err == nil) != (want != "") || (err == nil && p.String() != want) || (err != nil && !errors.Is(err, ErrAddress)) {
			t.Errorf("Network(%q) = %v, %v; want %q", in, p, err, want)
		}
	}
	for in, want := range map[string]int{"10.0.0.0/22": 1022, "10.0.0.0/30": 2, "10.0.0.0/31": 2, "10.0.0.5/32": 1} {
		p, err := Network(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(NetworkAddrs(p)); got != want {
			t.Errorf("%s has %d addresses, want %d", in, got, want)
		}
	}
}
