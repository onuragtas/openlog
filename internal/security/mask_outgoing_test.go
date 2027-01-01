package security

import (
	"regexp"
	"strings"
	"testing"
)

func TestMaskOutgoing(t *testing.T) {
	for in, want := range map[string]string{
		"paid with 4111 1111 1111 1111 today":                             "paid with [card number] today",
		"paid with 4111-1111-1111-1112 today":                             "paid with 4111-1111-1111-1112 today", // not a card number
		"to TR33 0006 1005 1978 6457 8413 26.":                            "to [bank account].",
		"to GB00WEST12345698765432":                                       "to GB00WEST12345698765432", // wrong check digits
		"mail from jane.doe@mail.example.com failed":                      "mail from j***@mail.example.com failed",
		"bot 123456789:" + strings.Repeat("A", 35):                        "bot ***",
		"DB_PASSWORD=hunter2 run":                                         "DB_PASSWORD=*** run",
		"Accepted publickey for deploy from 198.51.100.7 port 50122 ssh2": "Accepted publickey for deploy from 198.51.100.7 port 50122 ssh2",
		"at 1799157910123456789 pid 51234 order 20270105140514":           "at 1799157910123456789 pid 51234 order 20270105140514",
	} {
		if got := MaskOutgoing(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	got, err := MaskOutgoingJSON(map[string]any{"list": []any{"token=abc12345"}, "api_key": "x1", "nested": map[string]any{"password": "y2"}, "n": 12345678901234567, "html": "<a>"})
	if err != nil || string(got) != `{"api_key":"***","html":"<a>","list":["token=***"],"n":12345678901234567,"nested":{"password":"***"}}` {
		t.Errorf("%s %v", got, err)
	}
}

func TestWholeWord(t *testing.T) {
	for _, x := range []struct {
		value, text string
		want        bool
	}{
		{"192.0.2.1", "from 192.0.2.1 port 22", true}, {"192.0.2.1", "to 192.0.2.1:22", true}, {"192.0.2.1", "at 192.0.2.1.", true}, {"192.0.2.1", "from 192.0.2.12", false},
		{"192.0.2.1", "1192.0.2.1", false}, {"192.0.2.1", "192.0.2.1.5", false}, {"2001:db8::1", "from 2001:db8::1 port", true}, {"2001:db8::1", "2001:db8::1f", false},
		{"bob", "for bob from", true}, {"bob", "user=bob", true}, {"bob", "bobby", false}, {"bob", "bob.smith", false}, {"bob", "by bob.", true},
	} {
		if got := regexp.MustCompile(wholeWord(x.value)).MatchString(x.text); got != x.want {
			t.Errorf("%s in %q: %v", x.value, x.text, got)
		}
	}
}
