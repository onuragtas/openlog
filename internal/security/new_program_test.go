package security

import (
	"testing"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func TestPersonProgram(t *testing.T) {
	for program, want := range map[string]string{
		"/usr/bin/vim": "alice: /usr/bin/vim", "/usr/lib/postgresql/17/bin/psql": "alice: /usr/lib/postgresql/#/bin/psql",
		"/home/alice/target/debug/deps/shop-1a2b3c4d5e6f7a8b":            "alice: /home/alice/target/debug/deps/shop-#",
		"/opt/x/0f8fad5b-d9cb-469f-a165-70867728950e/run":                "alice: /opt/x/#/run",
		"/nix/store/0c1gbsdqzmvc4hr5blz1q5y6ijqn4vl2-git-2.47.0/bin/git": "alice: /nix/store/#-git-#/bin/git",
		"/tmp/x": "", "/run/user/1000/x": "", "nmap": "",
	} {
		if got := personProgram(&sensorevent.Process{Program: program, User: "root", LoginUser: "alice", StartedBy: sensorevent.StartedByPerson}); got != want {
			t.Errorf("%s: %q, want %q", program, got, want)
		}
	}
	if got := personProgram(&sensorevent.Process{Program: "/usr/bin/vim", LoginUser: "alice"}); got != "" {
		t.Errorf("nobody knows who started it: %q", got)
	}
}
