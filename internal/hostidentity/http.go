package hostidentity

import (
	"net/http"

	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
)

// SetRefused adds the response headers of a refused request: the reason, and for reasons that time or an administrator
// can fix, when to try again. The agent keeps the data until then.
func SetRefused(h http.Header, reason string) {
	h.Set(wire.RefusedHeader, reason)
	switch reason {
	case wire.ReasonKeyMismatch, wire.ReasonRevoked, wire.ReasonClockSkew, wire.ReasonBadSignature, wire.ReasonHostLimit, wire.ReasonOff:
		h.Set("Retry-After", "60")
	}
}

// RefusedMessage explains a reason to whoever reads the agent's log.
func RefusedMessage(reason string) string {
	const prefix = "host identity refused: "
	switch reason {
	case wire.ReasonMalformed:
		return prefix + "the identity header cannot be read"
	case wire.ReasonClockSkew:
		return prefix + "the signature's time is too far from the server's clock; check the host's clock (NTP)"
	case wire.ReasonBadSignature:
		return prefix + "the signature does not match the request; something between the agent and openlog changes the path or the body"
	case wire.ReasonReplay:
		return prefix + "this request was already received"
	case wire.ReasonKeyMismatch:
		return prefix + "this host id is bound to another key; an administrator can approve this one in openlog (Fleet, Host identity)"
	case wire.ReasonRevoked:
		return prefix + "the key of this host was revoked"
	case wire.ReasonPayloadMismatch:
		return prefix + "the data names another host than the signature"
	case wire.ReasonUnsigned:
		return prefix + "this host has a bound key, and the request is not signed"
	case wire.ReasonOff:
		return prefix + "security data needs a proven host, and host identity is off for this organization; switch it to observe or enforce (Fleet, Host identity)"
	case wire.ReasonHostLimit:
		return prefix + "the organization reached its limit of enrolled hosts"
	}
	return prefix + reason
}
