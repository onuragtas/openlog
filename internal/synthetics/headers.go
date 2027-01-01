package synthetics

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/onuragtas/openlog/internal/alert/secrets"
)

// Request headers that can carry a credential are write-only (D-169): the API answers with their names, never with their values,
// because every viewer may read a check. Everything here follows from one rule, the one D-166 set for integration passwords: a stored
// value goes only where the person who entered it sent it.

// plainHeaders are the headers whose value is shown. Every other one counts as a secret: a token travels under any name, and hiding a
// harmless value costs less than showing one that is not.
var plainHeaders = map[string]bool{
	"accept": true, "accept-charset": true, "accept-encoding": true, "accept-language": true, "accept-version": true, "api-version": true,
	"cache-control": true, "content-encoding": true, "content-language": true, "content-type": true, "dnt": true, "if-match": true,
	"if-modified-since": true, "if-none-match": true, "if-unmodified-since": true, "origin": true, "pragma": true, "range": true,
	"referer": true, "user-agent": true, "x-api-version": true, "x-forwarded-host": true, "x-forwarded-proto": true, "x-requested-with": true,
}

// SecretHeader reports whether the value of the header is write-only.
func SecretHeader(name string) bool { return !plainHeaders[strings.ToLower(strings.TrimSpace(name))] }

// errSecretHeaders is the outcome of a run whose stored header values cannot be read.
var errSecretHeaders = errors.New("a stored header value cannot be read, because OPENLOG_SECRETS_KEY is missing or has changed; enter the value again")

// splitHeaders separates the values that are shown from those that are not.
func splitHeaders(h map[string]string) (plain, secret map[string]string) {
	plain, secret = map[string]string{}, map[string]string{}
	for k, v := range h {
		if SecretHeader(k) {
			secret[k] = v
		} else {
			plain[k] = v
		}
	}
	return plain, secret
}

func sortedNames(h map[string]string) []string {
	out := make([]string, 0, len(h))
	for k := range h {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func lookupHeader(h map[string]string, name string) (string, string, bool) {
	for k, v := range h {
		if strings.EqualFold(k, name) {
			return k, v, true
		}
	}
	return "", "", false
}

// MergeHeaders completes a validated input with the secret header values stored before (old, sent to oldURL so far), and leaves the whole set in
// in.Headers. A value that is sent replaces the stored one; an empty value or none keeps it. secret_headers, when it is sent, is
// the list of the stored ones to keep. Nothing stored follows the check to another host.
func MergeHeaders(in *Input, old map[string]string, oldURL string) error {
	if !in.IsHTTP() {
		in.Headers, in.SecretHeaders = map[string]string{}, nil
		return nil
	}
	if in.Headers == nil {
		in.Headers = map[string]string{}
	}
	keep := old
	if in.SecretHeaders != nil {
		keep = map[string]string{}
		for _, name := range *in.SecretHeaders {
			name = strings.TrimSpace(name)
			if k, v, ok := lookupHeader(old, name); ok {
				keep[k] = v
			} else if _, v, sent := lookupHeader(in.Headers, name); !sent || v == "" {
				return invalid("secret_headers", name+" has no stored value; send it in headers")
			}
		}
	}
	var kept []string
	for name, v := range keep {
		k, sent, ok := lookupHeader(in.Headers, name)
		if ok && sent != "" {
			continue
		}
		delete(in.Headers, k)
		in.Headers[name] = v
		kept = append(kept, name)
	}
	if len(kept) > 0 && !sameRecipient(oldURL, in.URL) {
		slices.Sort(kept)
		return invalid("headers", "enter the value of "+strings.Join(kept, ", ")+" again: the host of the url changed, and a stored value is not sent to a new place (leave the name out of secret_headers to remove it)")
	}
	if len(in.Headers) > MaxHeaders {
		return invalid("headers", "at most 20 headers")
	}
	in.SecretHeaders = nil
	return nil
}

// recipient names who receives a request to u: scheme, host and port.
func recipient(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[strings.ToLower(u.Scheme)]
	}
	return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Hostname()) + ":" + port
}

func recipientOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return recipient(u)
}

// sameRecipient reports whether a credential for a may go to b: the same scheme, host and port, or the same host's usual step from
// http to https.
func sameRecipient(a, b string) bool {
	ra, rb := recipientOf(a), recipientOf(b)
	if ra == "" || rb == "" {
		return false
	}
	host, plain := strings.CutPrefix(ra, "http://")
	return ra == rb || plain && strings.HasSuffix(host, ":80") && rb == "https://"+strings.TrimSuffix(host, ":80")+":443"
}

// headersAAD binds the sealed values to the check and to who receives them, so that a row whose url was changed without going through
// MergeHeaders does not decrypt.
func headersAAD(orgID, id, rawURL string) string {
	return orgID + "/synthetic_check/" + id + "/" + recipientOf(rawURL)
}

// storedHeaders is how the headers of a check are kept.
type storedHeaders struct {
	plain  map[string]string
	sealed string
	keyID  string
	names  []string
}

// sealHeaders splits headers for storage. Without a key everything stays in plain, as before; the API hides the values either way.
func sealHeaders(kr *secrets.Keyring, orgID, id, rawURL string, headers map[string]string) (storedHeaders, error) {
	plain, secret := splitHeaders(headers)
	if len(secret) == 0 {
		return storedHeaders{plain: plain, names: []string{}}, nil
	}
	if !kr.Configured() {
		return storedHeaders{plain: headers, names: []string{}}, nil
	}
	b, err := json.Marshal(secret)
	if err != nil {
		return storedHeaders{}, err
	}
	sealed, keyID, err := kr.Encrypt(b, headersAAD(orgID, id, rawURL))
	return storedHeaders{plain: plain, sealed: sealed, keyID: keyID, names: sortedNames(secret)}, err
}

// open returns every header with its value.
func (s storedHeaders) open(kr *secrets.Keyring, orgID, id, rawURL string) (map[string]string, error) {
	out := map[string]string{}
	if s.sealed != "" {
		b, err := kr.Decrypt(s.sealed, headersAAD(orgID, id, rawURL))
		if err != nil {
			return nil, fmt.Errorf("%w (%v)", errSecretHeaders, err)
		}
		if err := json.Unmarshal(b, &out); err != nil {
			return nil, err
		}
	}
	for k, v := range s.plain { // what an older binary wrote is newer than what it does not know of
		if old, _, ok := lookupHeader(out, k); ok {
			delete(out, old)
		}
		out[k] = v
	}
	return out, nil
}

// secretNames are the names of the headers with a stored value that is not shown.
func (s storedHeaders) secretNames() []string {
	_, secret := splitHeaders(s.plain)
	for _, n := range s.names {
		if _, _, ok := lookupHeader(secret, n); !ok {
			secret[n] = ""
		}
	}
	return sortedNames(secret)
}
