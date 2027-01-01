package scanner

// SandboxArg is the first argument of the scanner when it starts one of its programs through itself.
const SandboxArg = "-start-sandboxed"

// hiddenDir is the directory the started programs must not open: the scanner's key is in it, and they run as the same user ("" = none).
var hiddenDir string
