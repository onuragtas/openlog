package scanner

import "github.com/onuragtas/openlog/internal/confine"

// SandboxArg is the first argument of the scanner when it starts one of its programs through itself.
const SandboxArg = confine.Arg

// hiddenDir is the directory the started programs must not open: the scanner's key is in it, and they run as the same user ("" = none).
var hiddenDir string

func sandboxed(path string, args []string) (string, []string) {
	return confine.Command(path, args, confine.Limits{HiddenDir: hiddenDir})
}
