// Package mask removes secrets from command lines before they leave the host (semantic-conventions §3.5). The
// implementation is shared with openlog-security-agent: libs/release/mask.
package mask

import "github.com/onuragtas/openlog/libs/release/mask"

// Redacted replaces every masked value.
const Redacted = mask.Redacted

// Cmdline masks secrets in a space-joined command line (mask.Cmdline).
func Cmdline(exe, s string) string { return mask.Cmdline(exe, s) }

// Text masks secrets in free text such as log lines (mask.Text).
func Text(s string) string { return mask.Text(s) }

// Truncate shortens s to at most n bytes without splitting a UTF-8 sequence.
func Truncate(s string, n int) string { return mask.Truncate(s, n) }
