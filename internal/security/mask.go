package security

import (
	"regexp"
	"sort"
)

const maskText = "***"

// Mask hides credentials in text that is about to be stored as evidence. It is a second line of defence: agents mask command
// lines themselves, but log bodies are user data and arrive as they were written.
//
// It looks for the shape of a secret, so it cannot find one that looks like an ordinary word. What it replaces is constant, which
// keeps masked text usable in the identity of a finding.
func Mask(s string) string {
	for _, m := range masks {
		s = m.re.ReplaceAllString(s, m.to)
	}
	return s
}

// secretName is a name whose value is a credential.
var secretName = regexp.MustCompile(`(?i)(pass(wd|word|phrase)?|pwd|secret|token|api[-_]?key|access[-_]?key|private[-_]?key|credential|authorization|cookie)s?$`)

const secretWord = `[\w.-]*(?:passw(?:or)?d|passphrase|pwd|secret|token|api[-_]?key|access[-_]?key|private[-_]?key|credentials?)`

var masks = []struct {
	re *regexp.Regexp
	to string
}{
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(?:-----END [A-Z ]*PRIVATE KEY-----|$)`), maskText},
	// https://user:password@host
	{regexp.MustCompile(`(?i)([a-z][a-z0-9+.-]*://[^\s/:@'"]*):[^\s/@'"]+@`), "${1}:" + maskText + "@"},
	{regexp.MustCompile(`(?i)\b(bearer|basic)\s+[a-z0-9+/_.=~-]{8,}`), "${1} " + maskText},
	{regexp.MustCompile(`(?i)\b((?:proxy-)?authorization|(?:set-)?cookie|x-api-key)(["']?\s*[:=]\s*["']?)[^\s"']+`), "${1}${2}" + maskText},
	// "password": "x", password=x, DB_PASSWORD='x y'. A bare colon needs a space after it: "pam_unix(passwd:chauthtok)" is
	// the name of a PAM service.
	{regexp.MustCompile(`(?i)(` + secretWord + `(?:["']?\s*=\s*|["']\s*:\s*|:\s+))(?:"[^"]*"|'[^']*'|[^\s"',;&]+)`), "${1}" + maskText},
	// --password x, --token x
	{regexp.MustCompile(`(?i)(--?` + secretWord + `\s+)(?:"[^"]*"|'[^']*'|[^\s"'-][^\s"']*)`), "${1}" + maskText},
	// curl -u user:password, mysql -ppassword
	{regexp.MustCompile(`(\s(?:-u|--user)[\s=]+[^\s:]+:)[^\s]+`), "${1}" + maskText},
	{regexp.MustCompile(`(\b(?:mysql|mysqldump|mysqladmin|mariadb|mariadb-dump)\b[^|;&]*?\s-p)[^\s-][^\s]*`), "${1}" + maskText},
	// sshpass -p password
	{regexp.MustCompile(`(\bsshpass\s+-p\s*)[^\s]+`), "${1}" + maskText},
	// Tokens recognisable by their prefix.
	{regexp.MustCompile(`\b(?:AKIA|ASIA)[A-Z0-9]{16}\b`), maskText},
	{regexp.MustCompile(`\b(?:gh[pousr]_[A-Za-z0-9]{20,}|github_pat_\w{20,}|glpat-[\w-]{16,}|xox[abprs]-[\w-]{10,}|sk-[\w-]{20,}|ol[a-z]{1,4}_[A-Za-z0-9]{20,})`), maskText},
	{regexp.MustCompile(`\beyJ[\w-]{8,}\.[\w-]{8,}\.[\w-]*`), maskText},
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
