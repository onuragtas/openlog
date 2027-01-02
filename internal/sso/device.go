package sso

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"html/template"
	"net/url"
	"time"

	"github.com/onuragtas/openlog/internal/auth"
)

// Single sign-on from an app on a device (docs/contracts/api.md "Single sign-on on a device", D-202).
//
//  1. The app makes a secret (verifier), keeps it in memory and sends its SHA-256 (StartDeviceLogin). It gets an address of this server with a
//     ticket, for the system's authentication browser.
//  2. The browser opens it (BeginDevice), which starts an ordinary sign-in there: state, binding cookie, identity provider.
//  3. The identity provider answers, every check of a sign-in in a browser is made, and instead of a session there is a page. It says which
//     device wants to sign in as whom. Its button leads to AppRedirect with a code.
//  4. The app exchanges the code and the verifier for a session (ExchangeDeviceCode), once.
//
// Anybody can register the scheme openlog:// on a phone, and an app cannot own an https address of a server it has never heard of. So the
// redirect is taken to be readable by others: the code is worth nothing without the verifier, and a wrong verifier uses it up. The page is
// there for the app that starts a sign-in of its own and hopes that the browser is still signed in at the identity provider: without the
// person nothing comes back (RFC 8252 §8.6). The redirect is a constant, so there is nothing to redirect elsewhere.

const (
	// AppRedirect is where the app takes over again. The code is never the session: that is only in the answer to ExchangeDeviceCode.
	AppRedirect = "openlog://sso"

	deviceBeginPath     = "/api/v1/sso/device/begin"
	deviceSignedOutPath = "/api/v1/sso/device/signed-out"

	deviceTicketTTL = 2 * time.Minute
	deviceCodeTTL   = 2 * time.Minute
	// ErrCodeCancelled comes back to the app when the person says no on the page.
	ErrCodeCancelled = "cancelled"
)

var errDeviceCode = &auth.Error{Code: auth.CodeUnauthenticated, Message: "this sign-in has expired or was already used; start it again"}

// DevicePage is what the browser shows at the end of its part.
type DevicePage struct {
	// Link leads back to the app; Cancel is set when the person has a choice.
	Link, Cancel string
	// For a sign-in: who signs in where.
	DeviceName, Email, Organization string
	// Error is an ErrCode…; Test: the page ends a test sign-in, SignedOut a sign-out.
	Error           string
	Test, SignedOut bool
}

func appLink(key, value string) string { return AppRedirect + "?" + url.Values{key: {value}}.Encode() }

func deviceFailure(code string, test bool) *DevicePage {
	return &DevicePage{Link: appLink("error", code), Error: code, Test: test}
}

// DeviceSignedOutPage ends a sign-out that a device started.
func DeviceSignedOutPage() *DevicePage {
	return &DevicePage{Link: appLink("signed_out", "1"), SignedOut: true}
}

// DeviceStart is the address that the app opens in the system's authentication browser.
type DeviceStart struct {
	URL     string
	Expires time.Time
}

// StartDeviceLogin prepares a sign-in of an app for email (public, rate limited). challenge is the SHA-256 of the app's secret, base64url
// without padding.
func (s *Service) StartDeviceLogin(ctx context.Context, email, challenge, deviceName string, meta auth.ClientMeta) (DeviceStart, error) {
	if err := s.allowIP(ctx, "start", meta.IP, startPerIP); err != nil {
		return DeviceStart{}, err
	}
	deviceName, err := auth.CleanDeviceName(deviceName)
	if err != nil {
		return DeviceStart{}, err
	}
	sum, err := base64.RawURLEncoding.Strict().DecodeString(challenge)
	if err != nil || len(sum) != sha256.Size {
		return DeviceStart{}, invalid("code_challenge must be a SHA-256 in base64url without padding")
	}
	errNone := notFound("single sign-on is not set up for this e-mail domain")
	if !s.Available() {
		return DeviceStart{}, errNone
	}
	c, ok, err := s.enabledConnectionFor(ctx, email)
	if err != nil {
		return DeviceStart{}, err
	}
	if !ok {
		return DeviceStart{}, errNone
	}
	return s.startDevice(ctx, DeviceSignIn{Purpose: PurposeLogin, OrgID: c.OrgID, ConnectionID: c.ID, ConfigVersion: c.ConfigVersion,
		DeviceName: deviceName, Challenge: sum})
}

func (s *Service) startDevice(ctx context.Context, d DeviceSignIn) (DeviceStart, error) {
	ticket, err := auth.NewOpaqueToken()
	if err != nil {
		return DeviceStart{}, err
	}
	now := s.now()
	d.TicketHash, d.CreatedAt, d.ExpiresAt = hashToken(ticket), now, now.Add(deviceTicketTTL)
	if err := s.store.CreateDeviceSignIn(ctx, &d); err != nil {
		return DeviceStart{}, s.fail(err)
	}
	return DeviceStart{URL: s.cfg.PublicURL + deviceBeginPath + "?ticket=" + url.QueryEscape(ticket), Expires: d.ExpiresAt}, nil
}

// BeginDevice starts the browser's part (GET /api/v1/sso/device/begin). The ticket works once. Whoever takes it can only sign in for the app
// that made it. On failure the page is set.
func (s *Service) BeginDevice(ctx context.Context, ticket string, meta auth.ClientMeta) (Start, *DevicePage) {
	if ticket == "" || len(ticket) > 256 {
		return Start{}, deviceFailure(ErrCodeInvalidRequest, false)
	}
	now := s.now()
	d, err := s.store.BeginDeviceSignIn(ctx, hashToken(ticket), now, now.Add(s.cfg.LoginTTL))
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			return Start{}, deviceFailure(ErrCodeExpired, false)
		}
		s.log.Error("cannot begin single sign-on of a device", "err", err)
		return Start{}, deviceFailure(ErrCodeUnavailable, false)
	}
	test := d.Purpose == PurposeTest
	c, err := s.store.GetConnectionByID(ctx, d.ConnectionID)
	if err != nil {
		return Start{}, deviceFailure(ErrCodeUnavailable, test)
	}
	if c.ConfigVersion != d.ConfigVersion {
		return Start{}, deviceFailure(ErrCodeExpired, test)
	}
	if !c.Enabled && !test {
		return Start{}, deviceFailure(ErrCodeDisabled, test)
	}
	st, err := s.beginFor(ctx, c, d.Purpose, d.ActorUserID, "/", d.ID)
	if err != nil {
		s.log.Warn("cannot start single sign-on", "org_id", c.OrgID, "connection_id", c.ID, "err", err)
		s.audit(ctx, c.OrgID, "", "", meta.IP, "sso.login_failed", "sso_connection", c.ID, map[string]any{"reason": ErrCodeUnavailable, "error": truncate(err.Error(), 300)})
		return Start{}, deviceFailure(ErrCodeUnavailable, test)
	}
	return st, nil
}

func deviceTokenAAD(id string) string { return "device-sign-in-id-token:" + id }

// grantDevice ends the browser's part of a sign-in: the identity provider has said who it is, and the app may fetch the session.
func (s *Service) grantDevice(ctx context.Context, c Connection, st LoginState, id Identity, u auth.User, jit bool, meta auth.ClientMeta) Outcome {
	fail := func(code string, err error) Outcome { return s.failure(ctx, &st, &c, code, err, meta, id.Email) }
	now := s.now()
	d, err := s.store.GetDeviceSignIn(ctx, st.DeviceSignInID, now)
	if errors.Is(err, auth.ErrNotFound) {
		return fail(ErrCodeExpired, errors.New("the sign-in of the device has expired"))
	}
	if err != nil {
		return fail(ErrCodeUnavailable, err)
	}
	org, err := s.users.GetOrganization(ctx, c.OrgID)
	if err != nil {
		return fail(ErrCodeUnavailable, err)
	}
	code, err := auth.NewOpaqueToken()
	if err != nil {
		return fail(ErrCodeUnavailable, err)
	}
	if id.IDToken != "" && len(id.IDToken) <= maxStoredIDToken {
		if sealed, err := s.cfg.SecretBox.Seal([]byte(id.IDToken), deviceTokenAAD(d.ID)); err == nil {
			d.IDTokenEnc = sealed
		}
	}
	id.Groups = nil // used up by provision
	d.CodeHash, d.UserID, d.Result, d.JIT, d.ExpiresAt = hashToken(code), u.ID, &id, jit, now.Add(deviceCodeTTL)
	if err := s.store.GrantDeviceSignIn(ctx, d, now); err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			return fail(ErrCodeExpired, errors.New("the sign-in of the device has expired"))
		}
		return fail(ErrCodeUnavailable, err)
	}
	return Outcome{Device: &DevicePage{Link: appLink("code", code), Cancel: appLink("error", ErrCodeCancelled), DeviceName: d.DeviceName,
		Email: u.Email, Organization: org.Name}}
}

// ExchangeDeviceCode gives the app its session for the code of the redirect and the secret it has kept (public, rate limited). The code is
// gone after the first try, right or wrong. What may have changed since the identity provider answered is looked at again.
func (s *Service) ExchangeDeviceCode(ctx context.Context, code, verifier string, meta auth.ClientMeta) (auth.LoginResult, error) {
	if err := s.allowIP(ctx, "device-exchange", meta.IP, startPerIP); err != nil {
		return auth.LoginResult{}, err
	}
	if code == "" || len(code) > 256 {
		return auth.LoginResult{}, errDeviceCode
	}
	d, err := s.store.TakeDeviceSignIn(ctx, hashToken(code), s.now())
	if errors.Is(err, auth.ErrNotFound) {
		return auth.LoginResult{}, errDeviceCode
	}
	if err != nil {
		return auth.LoginResult{}, s.fail(err)
	}
	refuse := func(reason string) (auth.LoginResult, error) {
		s.log.Warn("single sign-on of a device refused", "reason", reason, "org_id", d.OrgID, "connection_id", d.ConnectionID)
		s.audit(ctx, d.OrgID, "", "", meta.IP, "sso.login_failed", "sso_connection", d.ConnectionID,
			map[string]any{"reason": reason, "purpose": d.Purpose, "device_name": d.DeviceName})
		return auth.LoginResult{}, errDeviceCode
	}
	// 43 characters are 256 bits in base64url, the least RFC 7636 allows.
	if sum := sha256.Sum256([]byte(verifier)); len(verifier) < 43 || len(verifier) > 128 || len(d.Challenge) != sha256.Size ||
		subtle.ConstantTimeCompare(sum[:], d.Challenge) != 1 {
		return refuse("wrong_verifier")
	}
	if d.Purpose != PurposeLogin || d.Result == nil {
		return refuse(ErrCodeInvalidRequest)
	}
	c, err := s.store.GetConnectionByID(ctx, d.ConnectionID)
	if err != nil && !errors.Is(err, auth.ErrNotFound) {
		return auth.LoginResult{}, s.fail(err)
	}
	if err != nil || !c.Enabled || c.ConfigVersion != d.ConfigVersion {
		return refuse(ErrCodeDisabled)
	}
	u, err := s.users.GetUser(ctx, d.UserID)
	if err == nil {
		_, err = s.users.GetMembership(ctx, c.OrgID, d.UserID)
	}
	if errors.Is(err, auth.ErrNotFound) {
		return refuse(ErrCodeNotMember)
	}
	if err != nil {
		return auth.LoginResult{}, s.fail(err)
	}
	if u.DisabledAt != nil {
		return refuse(ErrCodeAccountDisabled)
	}
	id := *d.Result
	if len(d.IDTokenEnc) > 0 {
		if tok, err := s.cfg.SecretBox.Open(d.IDTokenEnc, deviceTokenAAD(d.ID)); err == nil {
			id.IDToken = string(tok)
		}
	}
	res, _, err := s.startSession(ctx, c, u, id, sessionStart{jit: d.JIT, deviceName: d.DeviceName}, meta)
	if err != nil {
		return auth.LoginResult{}, s.fail(err)
	}
	return res, nil
}

// ---- the page ----

type devicePageTexts struct {
	Title, Question, Hint, Continue, Cancel, Failed, FailedHint, TestOK, TestFailed, SignedOut, Back string
}

var devicePageText = map[string]devicePageTexts{
	"en": {
		Title: "Sign in to the openlog app", Question: "The openlog app on this device wants to sign in.",
		Hint:     "Continue only if you have just started this in the app. If you have not, cancel.",
		Continue: "Continue in the app", Cancel: "Cancel",
		Failed: "The sign-in did not work.", FailedHint: "Go back to the app to see why and try again.",
		TestOK: "The test sign-in worked.", TestFailed: "The test sign-in did not work.", SignedOut: "You are signed out.", Back: "Back to the app",
	},
	"tr": {
		Title: "openlog uygulamasında oturum aç", Question: "Bu cihazdaki openlog uygulaması oturum açmak istiyor.",
		Hint:     "Yalnızca bunu az önce uygulamada siz başlattıysanız devam edin. Başlatmadıysanız iptal edin.",
		Continue: "Uygulamada devam et", Cancel: "İptal",
		Failed: "Oturum açılamadı.", FailedHint: "Nedenini görmek ve yeniden denemek için uygulamaya dönün.",
		TestOK: "Test oturumu başarılı.", TestFailed: "Test oturumu başarısız.", SignedOut: "Oturumunuz kapatıldı.", Back: "Uygulamaya dön",
	},
}

// DevicePageCSP allows the page its own style and nothing else; it runs no script and nobody may frame it.
const DevicePageCSP = "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

var devicePageTemplate = template.Must(template.New("sso-device").Parse(`<!doctype html><html lang="{{.Lang}}"><head><meta charset="utf-8">` +
	`<meta name="viewport" content="width=device-width, initial-scale=1"><meta name="referrer" content="no-referrer"><title>openlog</title><style>` +
	`:root{color-scheme:light dark}body{font:16px/1.5 system-ui,sans-serif;max-width:26rem;margin:0 auto;padding:3rem 1.25rem}` +
	`h1{font-size:1.25rem}dd{margin:0 0 .75rem;font-weight:600;overflow-wrap:anywhere}` +
	`a{display:block;padding:.8rem 1rem;margin-top:.75rem;border-radius:.5rem;text-align:center;text-decoration:none;border:1px solid #8888;color:inherit}` +
	`a.go{background:#1d4ed8;border-color:#1d4ed8;color:#fff}</style></head><body>` +
	`{{if .P.SignedOut}}<h1>{{.T.SignedOut}}</h1><a class="go" href="{{.Link}}">{{.T.Back}}</a>` +
	`{{else if .P.Error}}<h1>{{if .P.Test}}{{.T.TestFailed}}{{else}}{{.T.Failed}}{{end}}</h1><p>{{.T.FailedHint}}</p><a class="go" href="{{.Link}}">{{.T.Back}}</a>` +
	`{{else if .P.Test}}<h1>{{.T.TestOK}}</h1><a class="go" href="{{.Link}}">{{.T.Back}}</a>` +
	`{{else}}<h1>{{.T.Title}}</h1><p>{{.T.Question}}</p><dl><dd>{{.P.DeviceName}}</dd><dd>{{.P.Email}}</dd><dd>{{.P.Organization}}</dd></dl><p>{{.T.Hint}}</p>` +
	`<a class="go" href="{{.Link}}">{{.T.Continue}}</a><a href="{{.Cancel}}">{{.T.Cancel}}</a>{{end}}</body></html>`))

// HTML renders the page in the language of the browser ("" = English).
func (p *DevicePage) HTML(locale string) ([]byte, error) {
	t, ok := devicePageText[locale]
	if !ok {
		locale, t = "en", devicePageText["en"]
	}
	var buf bytes.Buffer
	// The links are made in this file from constants and an escaped code, and html/template knows no scheme of an app.
	err := devicePageTemplate.Execute(&buf, struct {
		Lang         string
		T            devicePageTexts
		P            *DevicePage
		Link, Cancel template.URL
	}{locale, t, p, template.URL(p.Link), template.URL(p.Cancel)})
	return buf.Bytes(), err
}
