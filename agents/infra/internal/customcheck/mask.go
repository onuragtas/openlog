// Package customcheck runs the custom checks of this host and exchanges them with openlog (docs/contracts/custom-checks.md).
package customcheck

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"math/big"
	"regexp"
	"strings"

	"github.com/onuragtas/openlog/libs/release/customcheck"
)

const masked = "***"

var (
	email = regexp.MustCompile(`[^\s@,;<>"']+@([^\s@,;<>"']+\.[^\s@,;<>"']+)`)
	iban  = regexp.MustCompile(`\b[A-Z]{2}\d{2}(?: ?[A-Z0-9]){11,30}\b`)
	// Card numbers begin with 2 to 6, which leaves most generated ids alone.
	card = regexp.MustCompile(`\b[2-6](?:[ -]?\d){12,18}\b`)
)

// hash is a keyed hash: without the key, which stays in the agent's state directory, trying all values of a small set proves nothing.
func hash(key []byte, v string) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(v))
	return hex.EncodeToString(m.Sum(nil)[:16])
}

func lastFour(v string) string {
	r := []rune(v)
	if len(r) < 8 {
		return masked
	}
	return masked + string(r[len(r)-4:])
}

// personal hides what nobody should send by mistake: e-mail addresses, IBANs and payment card numbers.
func personal(v string) string {
	v = email.ReplaceAllString(v, masked+"@$1")
	v = iban.ReplaceAllStringFunc(v, func(s string) string {
		if validIBAN(strings.ReplaceAll(s, " ", "")) {
			return lastFour(s)
		}
		return s
	})
	return card.ReplaceAllStringFunc(v, func(s string) string {
		if luhn(s) {
			return lastFour(s)
		}
		return s
	})
}

func validIBAN(s string) bool {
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
	return ok && new(big.Int).Mod(n, big.NewInt(97)).Int64() == 1
}

func luhn(s string) bool {
	sum, double := 0, false
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] < '0' || s[i] > '9' {
			continue
		}
		d := int(s[i] - '0')
		if double {
			if d *= 2; d > 9 {
				d -= 9
			}
		}
		sum, double = sum+d, !double
	}
	return sum%10 == 0
}

// show is the value of a column as it leaves the host.
func show(key []byte, v *string, mask, values string) string {
	switch {
	case v == nil:
		return "NULL"
	case mask == customcheck.MaskHash:
		return "#" + hash(key, *v)[:12]
	case mask == customcheck.MaskPartial || values == customcheck.ValuesMasked:
		return lastFour(*v)
	}
	return personal(*v)
}
