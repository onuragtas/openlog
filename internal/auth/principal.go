package auth

import (
	"context"
	"maps"
	"net/http"
	"time"
)

// Kind is how a request was authenticated.
type Kind string

// Authentication kinds.
const (
	KindSession    Kind = "session"
	KindAPIKey     Kind = "api_key"
	KindLicenseKey Kind = "license_key" // OPENLOG_AUTH_MODE=static only
	// KindDevice is a signed-in person holding the session as a bearer token instead of a cookie: the mobile
	// console (docs/plan/11-mobile-console.md §3.2). It carries a real user and their membership role, so it
	// reads what that person may read -- but Allow refuses it every UserOnly action, which is what keeps a
	// stolen phone from managing members, keys, the fleet or backend updates. Those with Permission.StepUp it may
	// do for a few minutes, and those with Permission.Fresh once, after the person has given their password again (elevation.go).
	KindDevice Kind = "device"
)

// HTTP headers used by the API.
const (
	// HeaderCSRF carries the session's CSRF token on mutating cookie-authenticated requests.
	HeaderCSRF = "X-CSRF-Token"
	// HeaderOrg selects the organization for users that belong to several.
	HeaderOrg = "X-Openlog-Org-Id"
	// HeaderConfirmation carries the confirmation that a device session got for this one request (elevation.go).
	HeaderConfirmation = "X-Openlog-Confirmation"
)

// Principal is the authenticated caller of one request. The API takes the
// tenant for ClickHouse queries only from TenantID.
type Principal struct {
	Kind Kind

	UserID    string
	Email     string
	Name      string
	SessionID string
	CSRFToken string // session principals only
	// SessionCreatedAt and AuthMethod are those of the session (Session.AuthMethod).
	SessionCreatedAt time.Time
	AuthMethod       string
	// DeviceName is the label of the session of a device, ElevatedUntil the end of its elevation in this organization (elevation.go);
	// zero = none. Both are empty for everybody else.
	DeviceName    string
	ElevatedUntil time.Time
	// Confirmed: the person has proved themselves for exactly this request, which Permission.Fresh asks for.
	Confirmed bool
	APIKeyID  string
	// APIKeyName is the name of the authenticating API key (key principals only); it names the
	// actor of the audit events the key writes.
	APIKeyName string
	// EmailVerified is false only for session users who signed up and have not confirmed their address.
	EmailVerified bool
	// Language is the session user's chosen language ("" = automatic: the browser's; D-095).
	Language string

	// Organization context. Empty for a user without memberships.
	OrgID    string
	OrgName  string
	TenantID string
	Role     Role
}

// IsUser reports whether a real person is behind the request, whether they hold the session in a cookie or,
// from a device, as a bearer token. Code that asks "is there a user here" (memberships, the user block of
// /auth/me, the unverified-sign-up gate) asks this. Code that enforces the device restriction compares
// Kind against KindSession directly, and only Allow does that.
func (p *Principal) IsUser() bool {
	return p != nil && (p.Kind == KindSession || p.Kind == KindDevice)
}

// Elevated reports whether the holder of this device session has just proved again who they are. It was read for this request, so it has not
// expired.
func (p *Principal) Elevated() bool {
	return p != nil && p.Kind == KindDevice && (p.Confirmed || !p.ElevatedUntil.IsZero())
}

// HasOrg reports whether the principal acts inside an organization.
func (p *Principal) HasOrg() bool { return p != nil && p.OrgID != "" && p.TenantID != "" }

// Actor is who performed a change, for the audit log. A change made with an API
// key has no user: UserID and Email are empty and the key is named instead, so
// the audit log never claims a person did it (D-133). Packages that write audit
// events carry the same five fields.
type Actor struct {
	UserID     string // signed-in user; "" for API keys
	Email      string // "" for API keys
	IP         string
	APIKeyID   string // authenticating API key; "" for users
	APIKeyName string // the key's name when the change was made
	// Device is the name of the device session the change came from, "" for a browser and a key; Elevated: after a step-up (D-181).
	Device   string
	Elevated bool
}

// WithDevice adds to the details of an audit event which device a change came from and whether it was elevated. It leaves details as it is.
func WithDevice(details map[string]any, device string, elevated bool) map[string]any {
	if device == "" {
		return details
	}
	out := map[string]any{"device_name": device}
	if elevated {
		out["elevated"] = true
	}
	maps.Copy(out, details)
	return out
}

// ActorOf describes p as the actor of an audit event.
func ActorOf(p *Principal, ip string) Actor {
	if p == nil {
		return Actor{IP: ip}
	}
	return Actor{UserID: p.UserID, Email: p.Email, IP: ip, APIKeyID: p.APIKeyID, APIKeyName: p.APIKeyName, Device: p.DeviceName, Elevated: p.Elevated()}
}

// Authenticator authenticates an HTTP request.
//
// Errors: ErrUnauthenticated (401), ErrPermissionDenied (403, e.g. CSRF or an
// organization the user does not belong to), ErrUnavailable (503).
type Authenticator interface {
	Authenticate(r *http.Request) (*Principal, error)
}

type principalKey struct{}

// WithPrincipal stores p in ctx.
func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFrom returns the principal stored by WithPrincipal.
func PrincipalFrom(ctx context.Context) (*Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(*Principal)
	return p, ok && p != nil
}

// IdentityProvider is the seam for external sign-in (OIDC/SAML, M4). An
// implementation verifies the provider's callback and returns a verified
// email; the service then maps it to a user and creates a normal session.
// Not implemented in M1.
type IdentityProvider interface {
	Name() string
	AuthCodeURL(state string) string
	Exchange(ctx context.Context, r *http.Request) (email string, err error)
}
