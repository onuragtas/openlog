package main

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
)

// "-configure -system-log on|off|auto": whether the agent reads the system log, which the security rules of openlog need (docs/contracts/security-operations.md §2).
// The file is changed line by line, like every other change of it, because it has the comments of whoever set the host up.

// syslogNames are the files syslog writes that the rules read.
var syslogNames = []string{"auth.log", "secure", "syslog", "messages"}

// readsSystemLog reports whether the configuration reads the journal or a file of syslog already.
func readsSystemLog(c *config.Config) bool {
	if !c.Logs.Enabled {
		return false
	}
	if c.Logs.Journald.Enabled {
		return true
	}
	return slices.ContainsFunc(c.Logs.Files, func(f config.LogFile) bool {
		base := f.Path[strings.LastIndexByte(f.Path, '/')+1:]
		return strings.HasPrefix(f.Path, "/var/log/") && slices.ContainsFunc(syslogNames, func(n string) bool { return strings.HasPrefix(base, n) || base == "*.log" || base == "*" })
	})
}

// setSystemLog sets logs.journald.enabled. It fails where the lines are not written the way it can change, such as "logs: {…}" on one line.
func setSystemLog(data []byte, on bool) ([]byte, error) {
	value := "false"
	if on {
		value = "true"
	}
	out, err := setNested(data, []string{"logs", "journald", "enabled"}, value)
	if err != nil {
		return nil, err
	}
	var got struct {
		Logs struct {
			Enabled  *bool `yaml:"enabled"`
			Journald struct {
				Enabled bool `yaml:"enabled"`
			} `yaml:"journald"`
		} `yaml:"logs"`
	}
	if err := yaml.Unmarshal(out, &got); err != nil || got.Logs.Journald.Enabled != on {
		return nil, fmt.Errorf("the logs section is written in a way this command cannot change; set logs.journald.enabled to %s by hand", value)
	}
	if on && got.Logs.Enabled != nil && !*got.Logs.Enabled {
		return nil, fmt.Errorf("logs.enabled is false: log collection was switched off on this host; switch it on first")
	}
	return out, nil
}

// setNested sets a scalar below block mappings, keeping everything else. What is missing of the path is added.
func setNested(data []byte, path []string, value string) ([]byte, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	lines := strings.SplitAfter(string(data), "\n")
	if n := len(lines); lines[n-1] == "" {
		lines = lines[:n-1]
	} else {
		lines[n-1] += "\n"
	}
	eol := "\n"
	if strings.Contains(string(data), "\r\n") {
		eol = "\r\n"
	}
	insert := func(at int, text ...string) []byte {
		return []byte(strings.Join(slices.Insert(slices.Clone(lines), at, text...), ""))
	}
	// missing renders what is left of the path, indented.
	missing := func(rest []string, indent int) []string {
		var out []string
		for i, k := range rest {
			l := strings.Repeat(" ", indent+2*i) + k + ":"
			if i == len(rest)-1 {
				l += " " + value
			}
			out = append(out, l+eol)
		}
		return out
	}
	if len(root.Content) == 0 {
		return insert(len(lines), missing(path, 0)...), nil
	}
	at := root.Content[0]
	indent := 0
	for i, key := range path {
		if at.Kind != yaml.MappingNode || at.Style&yaml.FlowStyle != 0 {
			return nil, fmt.Errorf("%s is not a block of lines; set %s by hand", strings.Join(path[:i], "."), strings.Join(path, "."))
		}
		var k, v *yaml.Node
		for j := 0; j+1 < len(at.Content); j += 2 {
			if at.Content[j].Value == key {
				k, v = at.Content[j], at.Content[j+1]
			}
		}
		if len(at.Content) > 0 {
			indent = at.Content[0].Column - 1
		}
		last := i == len(path)-1
		switch {
		case k == nil && i == 0:
			return insert(len(lines), missing(path, 0)...), nil
		case k == nil: // before the first key of this block, whose place is known
			return insert(at.Content[0].Line-1, missing(path[i:], indent)...), nil
		case last:
			if v.Kind != yaml.ScalarNode || v.Line != k.Line {
				return nil, fmt.Errorf("%s has no plain value", strings.Join(path, "."))
			}
			l := lines[v.Line-1]
			from := v.Column - 1
			if v.Value == "" && v.Tag == "!!null" {
				from = strings.Index(l, ":") + 1
				lines[v.Line-1] = l[:from] + " " + value + l[from:]
			} else {
				lines[v.Line-1] = l[:from] + value + l[from+len(v.Value):]
			}
			return []byte(strings.Join(lines, "")), nil
		case v.Kind == yaml.ScalarNode && v.Tag == "!!null": // "journald:" with nothing under it
			return insert(k.Line, missing(path[i+1:], k.Column-1+2)...), nil
		}
		at = v
	}
	return nil, fmt.Errorf("cannot set %s", strings.Join(path, "."))
}
