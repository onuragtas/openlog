package security

import (
	"encoding/json"
	"math/big"
	"regexp"
	"strings"
)

// What is sent out of the installation is masked once more, and for more than credentials (docs/contracts/security-review.md §4). Evidence
// and findings were masked when they were stored; log lines are user data and arrive here as they were written.

var outgoingMasks = []struct {
	re *regexp.Regexp
	to string
}{
	// Keys recognisable by their form that Mask leaves alone, because what it replaces is part of the identity of stored findings.
	{regexp.MustCompile(`\b\d{8,10}:[A-Za-z0-9_-]{35}\b`), maskText},
	{regexp.MustCompile(`\bAIza[A-Za-z0-9_-]{35}`), maskText},
	{regexp.MustCompile(`\b(?:npm_[A-Za-z0-9]{30,}|[sr]k_(?:live|test)_[A-Za-z0-9]{16,})`), maskText},
	// An address of a person; its domain and first letter tell two of them apart.
	{regexp.MustCompile(`\b([A-Za-z0-9])[A-Za-z0-9._%+-]*@([A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,})\b`), "${1}" + maskText + "@${2}"},
}

var (
	cardNumber = regexp.MustCompile(`\b[3-6]\d{3}(?:[ -]?\d){9,15}\b`)
	iban       = regexp.MustCompile(`\b[A-Z]{2}\d{2}(?: ?[A-Z0-9]{4}){2,7}(?: ?[A-Z0-9]{1,3})?\b`)
)

// MaskOutgoing masks text before it leaves the installation: credentials, card and account numbers, addresses of people.
func MaskOutgoing(s string) string {
	s = Mask(s)
	for _, m := range outgoingMasks {
		s = m.re.ReplaceAllString(s, m.to)
	}
	s = cardNumber.ReplaceAllStringFunc(s, func(v string) string {
		if luhn(v) {
			return "[card number]"
		}
		return v
	})
	return iban.ReplaceAllStringFunc(s, func(v string) string {
		if validIBAN(v) {
			return "[bank account]"
		}
		return v
	})
}

// MaskOutgoingJSON encodes v with every text in it masked. It masks before it encodes: quoting would hide the form of a secret.
func MaskOutgoingJSON(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var x any
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.UseNumber()
	if err := d.Decode(&x); err != nil {
		return nil, err
	}
	var b strings.Builder
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false) // < and > are as readable for the reader as they are for a person
	if err := e.Encode(maskValue(x)); err != nil {
		return nil, err
	}
	return []byte(strings.TrimSpace(b.String())), nil
}

func maskValue(v any) any {
	switch x := v.(type) {
	case string:
		return MaskOutgoing(Clean(x, len(x)+4))
	case []any:
		for i := range x {
			x[i] = maskValue(x[i])
		}
	case map[string]any:
		for k, e := range x {
			if s, ok := e.(string); ok && s != "" && secretName.MatchString(k) {
				x[k] = maskText
				continue
			}
			x[k] = maskValue(e)
		}
	}
	return v
}

func luhn(s string) bool {
	sum, n := 0, 0
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] < '0' || s[i] > '9' {
			continue
		}
		d := int(s[i] - '0')
		if n%2 == 1 {
			if d *= 2; d > 9 {
				d -= 9
			}
		}
		sum += d
		n++
	}
	return n >= 13 && n <= 19 && sum%10 == 0
}

func validIBAN(s string) bool {
	s = strings.ReplaceAll(s, " ", "")
	if len(s) < 15 || len(s) > 34 {
		return false
	}
	var digits strings.Builder
	for _, r := range s[4:] + s[:4] {
		if r >= 'A' && r <= 'Z' {
			digits.WriteString(big.NewInt(int64(r - 'A' + 10)).String())
		} else {
			digits.WriteRune(r)
		}
	}
	n, ok := new(big.Int).SetString(digits.String(), 10)
	return ok && n.Mod(n, big.NewInt(97)).Int64() == 1
}
