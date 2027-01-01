package posture

import (
	"context"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// secretAge: a program that has run for less is not reported. A command somebody types is over before anybody can act on it, and would open and close a finding each time.
const secretAge = 10 * time.Minute

var (
	// secretOption is the last part of an option's name that takes a secret: --requirepass, --db-password, -Dapp.token.
	secretOption = regexp.MustCompile(`(?i)^(?:-{1,2}|-D)?(?:[a-z0-9]+[-_.])*(?:[a-z0-9]*(?:password|passwd|passphrase|requirepass|masterauth)|pass|pwd|secret|token|api[-_]?key|secret[-_]?key|access[-_]?key|auth[-_]?key)$`)
	// notSecret are names that end alike and say where the secret is, or whether there is one.
	notSecret = regexp.MustCompile(`(?i)(?:^|[-_.])(?:no|allow|enable|disable|require|use|skip|hide|max|min)[-_.](?:[a-z]+[-_.])*(?:password|passwd|pass|token|secret|key)$`)
	userInfo  = regexp.MustCompile(`^(?:[A-Za-z_-][A-Za-z0-9_.-]*=)?[A-Za-z][A-Za-z0-9+.-]*://[^\s:/@]*:([^\s@/]+)@`)
	// noValue is what stands in the place of a secret: a switch, a path, a variable, something that was blanked already.
	noValue = regexp.MustCompile(`(?i)^(?:|true|false|yes|no|on|off|none|null|[01]|x+|\*+|[./@~].*|file:.*|env:.*|fd:.*|pass:|stdin|-.*|[$%<{].*|\[.*\])$`)
)

// secrets reports programs that were started with a password or a token in their arguments, which every user of the host can read. Only the option is named.
func (h *Host) secrets(_ context.Context, r *result) error {
	procs, err := h.procs()
	if err != nil {
		return err
	}
	byID := h.containers(procs)
	for i := range procs {
		p := &procs[i]
		if h.now().Sub(p.started) < secretAge {
			continue
		}
		where := ""
		if c := byID[p.container]; c != nil {
			where = " in container " + c.name
		}
		for _, option := range secretArgs(p.args) {
			r.add(sensorevent.StateSecretInArguments, program(p)+where, option, "%s%s was started with a secret in its arguments, in %q (the value is not shown); everybody who can list the processes of the host can read it", program(p), where, option)
		}
	}
	return nil
}

func program(p *process) string {
	name := strings.TrimSuffix(path.Base(strings.Fields(p.args[0] + " ?")[0]), ":")
	if name == "" || name == "/" || name == "." {
		name = p.comm
	}
	// What an interpreter runs says more than that it is one.
	if len(p.args) > 1 && !strings.HasPrefix(p.args[1], "-") && path.IsAbs(p.args[1]) && interpreters.MatchString(name) {
		name += " " + path.Base(p.args[1])
	}
	return name
}

var interpreters = regexp.MustCompile(`^(?:python|perl|ruby|php|node|bash|sh|dash)[0-9.]*$`)

var mysqlClients = regexp.MustCompile(`^(?:mysql|mysqldump|mysqladmin|mysqlimport|mysqlcheck|mysqlbinlog|mariadb|mariadb-dump|mariadb-admin|mariadb-binlog)$`)

// secretArgs names the options of a command line that hold a secret.
func secretArgs(args []string) []string {
	var out []string
	// Programs that rewrite their title leave it in one piece.
	if len(args) == 1 {
		args = strings.Fields(args[0])
	}
	if len(args) == 0 {
		return nil
	}
	client := mysqlClients.MatchString(path.Base(args[0]))
	for i := 1; i < len(args); i++ {
		a := args[i]
		if m := userInfo.FindStringSubmatch(a); m != nil && !noValue.MatchString(m[1]) {
			name, _, _ := strings.Cut(a, "://")
			if k, _, ok := strings.Cut(name, "="); ok {
				out = append(out, k+" (a URL with a password)")
			} else {
				out = append(out, "a URL with a password")
			}
			continue
		}
		if strings.HasPrefix(a, "-Xmx") || len(a) > 4096 {
			continue
		}
		name, value, joined := strings.Cut(a, "=")
		if !joined {
			if client && len(a) > 2 && strings.HasPrefix(a, "-p") && !noValue.MatchString(a[2:]) {
				out = append(out, "-p")
				continue
			}
			// "--password x"; a bare word is an argument and not an option.
			if !strings.HasPrefix(a, "-") || i+1 >= len(args) {
				continue
			}
			value = args[i+1]
		}
		if secretOption.MatchString(name) && !notSecret.MatchString(name) && !noValue.MatchString(strings.Trim(value, `"'`)) {
			out = append(out, name)
		}
	}
	return out
}
