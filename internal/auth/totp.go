package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // RFC 6238 uses HMAC-SHA-1, and authenticator apps support nothing else reliably
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Time-based one-time passwords (RFC 6238) with the parameters every authenticator app knows: SHA-1, 6 digits, 30 seconds.
const (
	totpDigits    = 6
	totpPeriod    = 30 * time.Second
	totpSecretLen = 20
	// totpSkew is how many steps a code may be early or late: clocks differ, and typing takes time.
	totpSkew = 1
)

var base32Plain = base32.StdEncoding.WithPadding(base32.NoPadding)

func newTOTPSecret() ([]byte, error) {
	b := make([]byte, totpSecretLen)
	_, err := rand.Read(b)
	return b, err
}

func totpStep(at time.Time) int64 { return at.Unix() / int64(totpPeriod/time.Second) }

// totpCode is the code of one time step (RFC 4226 §5.3).
func totpCode(secret []byte, step int64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	m := hmac.New(sha1.New, secret)
	m.Write(msg[:])
	sum := m.Sum(nil)
	o := sum[len(sum)-1] & 0x0f
	n := binary.BigEndian.Uint32(sum[o:o+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", totpDigits, n%1_000_000)
}

// matchTOTP returns the time step code belongs to. Every step is compared, whatever the first ones say.
func matchTOTP(secret []byte, code string, at time.Time) (int64, bool) {
	now, found, ok := totpStep(at), int64(0), 0
	for d := int64(-totpSkew); d <= totpSkew; d++ {
		if subtle.ConstantTimeCompare([]byte(totpCode(secret, now+d)), []byte(code)) == 1 {
			found, ok = now+d, 1
		}
	}
	return found, ok == 1
}

// TOTPCode returns the code of secret (base32, as shown at setup) at a time. For tests and tools.
func TOTPCode(secret string, at time.Time) (string, error) {
	raw, err := base32Plain.DecodeString(strings.ToUpper(strings.ReplaceAll(secret, " ", "")))
	if err != nil {
		return "", err
	}
	return totpCode(raw, totpStep(at)), nil
}

// totpURI is what the QR code says (Key Uri Format).
func totpURI(issuer, account string, secret []byte) string {
	q := "secret=" + base32Plain.EncodeToString(secret) + "&issuer=" + url.PathEscape(issuer) +
		fmt.Sprintf("&algorithm=SHA1&digits=%d&period=%d", totpDigits, int(totpPeriod/time.Second))
	return "otpauth://totp/" + url.PathEscape(issuer) + ":" + url.PathEscape(account) + "?" + q
}

// Recovery codes: 80 random bits, so that a fast hash is enough to store them.
const (
	recoveryCodes   = 10
	recoveryCodeLen = 16 // base32 characters
)

// newRecoveryCodes returns codes as they are shown (xxxx-xxxx-xxxx-xxxx) and their hashes.
func newRecoveryCodes() (codes []string, hashes [][]byte, err error) {
	for range recoveryCodes {
		b := make([]byte, recoveryCodeLen*5/8)
		if _, err := rand.Read(b); err != nil {
			return nil, nil, err
		}
		c := strings.ToLower(base32Plain.EncodeToString(b))
		codes = append(codes, c[:4]+"-"+c[4:8]+"-"+c[8:12]+"-"+c[12:])
		hashes = append(hashes, HashSecret(c))
	}
	return codes, hashes, nil
}

// normalizeCode drops what people put between the characters of a code. totp reports whether it is one of the app, otherwise it may be a
// recovery code.
func normalizeCode(code string) (clean string, totp bool) {
	clean = strings.ToLower(strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' || r == '\t' || r == '\u00a0' {
			return -1
		}
		return r
	}, code))
	return clean, len(clean) == totpDigits && strings.Trim(clean, "0123456789") == ""
}
