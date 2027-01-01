// Package hostidentity is the wire format of openlog's per-host identity (docs/contracts/host-identity.md): how an
// agent signs a request and how ingest reads and checks that signature. Agents and backend share this one
// implementation, so the signed bytes cannot drift apart. It has no dependency outside the standard library.
//
// It lives in the libs/release module because that is the module both sides already build against; it has nothing to
// do with releases otherwise.
package hostidentity

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// Header carries the identity of a signed request:
	//
	//	v1.<host id>.<public key>.<unix ms>.<nonce>.<signature>
	//
	// Binary fields and the host id are unpadded base64url. One header instead of six: a proxy can only drop it as a
	// whole, and a request can only carry it once.
	Header = "Openlog-Host-Identity"
	// RefusedHeader names why ingest refused the identity of a request (a Reason value).
	RefusedHeader = "Openlog-Host-Identity-Refused"

	version = "v1"
	// context separates these signatures from any other use of an Ed25519 key.
	context = "openlog-host-identity-v1"

	// NonceSize is the length of the random nonce in bytes.
	NonceSize = 16
	// MaxHostIDLen bounds host.id (the backend stores at most this many bytes).
	MaxHostIDLen = 256
	// maxHeaderLen bounds the header before it is parsed.
	maxHeaderLen = 1024
)

// Reasons ingest reports in RefusedHeader and in its counters.
const (
	ReasonMalformed       = "malformed"        // the header cannot be read
	ReasonClockSkew       = "clock_skew"       // the timestamp is outside the accepted window
	ReasonBadSignature    = "bad_signature"    // the signature does not match the request (altered on the way, or forged)
	ReasonReplay          = "replay"           // this exact request was already received
	ReasonKeyMismatch     = "key_mismatch"     // the host id is bound to another key; an administrator has to decide
	ReasonRevoked         = "revoked"          // the key was revoked
	ReasonPayloadMismatch = "payload_mismatch" // the payload names another host than the signature
	ReasonUnsigned        = "unsigned"         // host data of a bound host without a signature
	ReasonHostLimit       = "host_limit"       // the organization reached its limit of enrolled hosts
	ReasonOff             = "identity_off"     // security data, and the organization has host identities switched off
	ReasonUnavailable     = "unavailable"      // the identity store cannot be reached
)

// ErrMalformed is returned by Parse.
var ErrMalformed = errors.New("hostidentity: malformed identity header")

// Request is what a signature covers.
type Request struct {
	Method string
	// Path is the route below the configured endpoint ("/v1/logs"), not the path of the URL the agent dialled: a proxy
	// may serve ingest under a prefix and strip it.
	Path string
	// LicenseKey is the license key the request is sent with. Only its hash is signed. It ties the request to one
	// organization: the same request cannot be handed to another one.
	LicenseKey string
	// BodySHA256 is the digest of the body before Content-Encoding (BodyDigest). Proxies may recompress a body; the
	// decoded bytes are what both ends agree on, and what ingest acts on.
	BodySHA256 [sha256.Size]byte
}

// BodyDigest returns the digest a signature covers: of the uncompressed body.
func BodyDigest(uncompressed []byte) [sha256.Size]byte { return sha256.Sum256(uncompressed) }

// Claim is a parsed identity header. Nothing in it is proven until Verify returns true.
type Claim struct {
	HostID    string
	PublicKey ed25519.PublicKey
	Time      time.Time // millisecond precision
	Nonce     [NonceSize]byte
	signature []byte
}

// message is the signed byte string. Every variable field is either of fixed length, encoded without newlines, or
// (method, path) unable to contain one, so two different requests never produce the same message.
func (c *Claim) message(r Request) []byte {
	// Trimmed like the header it travels in: HTTP removes surrounding blanks, a configuration file may not.
	key := sha256.Sum256([]byte(strings.TrimSpace(r.LicenseKey)))
	return []byte(strings.Join([]string{
		context,
		r.Method,
		r.Path,
		hex.EncodeToString(key[:]),
		b64.EncodeToString([]byte(c.HostID)),
		b64.EncodeToString(c.PublicKey),
		strconv.FormatInt(c.Time.UnixMilli(), 10),
		b64.EncodeToString(c.Nonce[:]),
		hex.EncodeToString(r.BodySHA256[:]),
	}, "\n"))
}

var b64 = base64.RawURLEncoding.Strict()

// Sign returns the value of Header for r at time now, with a fresh nonce. Sign when a request is sent, not when its
// payload is created: a payload may wait in a disk buffer for longer than the accepted clock skew, and a retry needs
// its own nonce.
func (k *Key) Sign(r Request, now time.Time) (string, error) {
	if strings.ContainsAny(r.Method+r.Path, "\r\n") {
		return "", errors.New("hostidentity: line break in method or path")
	}
	c := Claim{HostID: k.hostID, PublicKey: k.PublicKey(), Time: time.UnixMilli(now.UnixMilli())}
	if _, err := rand.Read(c.Nonce[:]); err != nil {
		return "", err
	}
	sig := ed25519.Sign(k.private, c.message(r))
	return strings.Join([]string{
		version,
		b64.EncodeToString([]byte(c.HostID)),
		b64.EncodeToString(c.PublicKey),
		strconv.FormatInt(c.Time.UnixMilli(), 10),
		b64.EncodeToString(c.Nonce[:]),
		b64.EncodeToString(sig),
	}, "."), nil
}

// Parse reads a Header value. It checks the form only.
func Parse(value string) (Claim, error) {
	if len(value) > maxHeaderLen {
		return Claim{}, ErrMalformed
	}
	f := strings.Split(value, ".")
	if len(f) != 6 || f[0] != version {
		return Claim{}, ErrMalformed
	}
	var c Claim
	host, err := b64.DecodeString(f[1])
	if err != nil || !ValidHostID(string(host)) {
		return Claim{}, ErrMalformed
	}
	c.HostID = string(host)
	pub, err := b64.DecodeString(f[2])
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return Claim{}, ErrMalformed
	}
	c.PublicKey = pub
	ms, err := strconv.ParseInt(f[3], 10, 64)
	// One spelling per number: message() signs the canonical one. The bound keeps time arithmetic in range.
	if err != nil || ms <= 0 || ms > 1<<50 || strconv.FormatInt(ms, 10) != f[3] {
		return Claim{}, ErrMalformed
	}
	c.Time = time.UnixMilli(ms)
	nonce, err := b64.DecodeString(f[4])
	if err != nil || len(nonce) != NonceSize {
		return Claim{}, ErrMalformed
	}
	copy(c.Nonce[:], nonce)
	c.signature, err = b64.DecodeString(f[5])
	if err != nil || len(c.signature) != ed25519.SignatureSize {
		return Claim{}, ErrMalformed
	}
	return c, nil
}

// Verify reports whether the holder of the claim's key signed r. It says nothing about whether that key belongs to
// the host, whether the time is acceptable or whether the request is new: those are the caller's checks.
func (c *Claim) Verify(r Request) bool {
	return len(c.PublicKey) == ed25519.PublicKeySize && len(c.signature) == ed25519.SignatureSize &&
		ed25519.Verify(c.PublicKey, c.message(r), c.signature)
}

// ValidHostID reports whether id can be bound to a key: what the backend stores as host_id, with no surrounding
// blanks (the agent sync endpoint trims them, which would make two spellings of one host) and nothing unprintable.
func ValidHostID(id string) bool {
	if id == "" || len(id) > MaxHostIDLen || !utf8.ValidString(id) || strings.TrimSpace(id) != id {
		return false
	}
	return !strings.ContainsFunc(id, func(r rune) bool { return !unicode.IsPrint(r) })
}

// Fingerprint is the SHA-256 of a public key in lowercase hex: what an administrator compares between the console and
// `openlog-infra-agent -identity` on the machine.
func Fingerprint(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:])
}
