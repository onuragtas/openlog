package api

import (
	"context"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/cloudconnect"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/diskspace"
	"github.com/onuragtas/openlog/internal/fleet"
	"github.com/onuragtas/openlog/internal/fleet/fleettest"
	"github.com/onuragtas/openlog/internal/intsettings"
	"github.com/onuragtas/openlog/internal/operator"
	"github.com/onuragtas/openlog/internal/quota"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/security/aireview"
	"github.com/onuragtas/openlog/internal/sourcemaps"
	"github.com/onuragtas/openlog/internal/sso"
	"github.com/onuragtas/openlog/internal/sso/ssomem"
	"github.com/onuragtas/openlog/internal/telegrambot"
	"github.com/onuragtas/openlog/internal/updatereq"
)

type call struct {
	method, path string
	body         any
}

// actionCalls is a request for every action that only people may do or that a phone proves itself for. An action that is added to the matrix needs one here, so that it is its
// endpoint that asks a phone for the proof, and not only the matrix that would.
var actionCalls = map[auth.Action][]call{
	auth.ActDirectAlerts: {{"POST", "/api/v1/alerts/channels", map[string]any{}}, {"PUT", "/api/v1/alerts/channels/x", map[string]any{}}, {"DELETE", "/api/v1/alerts/channels/x", nil},
		{"POST", "/api/v1/alerts/channels/x/test", nil}, {"POST", "/api/v1/alerts/routing-rules", map[string]any{}}, {"DELETE", "/api/v1/alerts/routing-rules/x", nil}},
	auth.ActManageCloudConnections: {{"POST", "/api/v1/cloud/connections", map[string]any{}}, {"PUT", "/api/v1/cloud/connections/x", map[string]any{}},
		{"DELETE", "/api/v1/cloud/connections/x", nil}, {"POST", "/api/v1/cloud/connections/test", map[string]any{}}},
	auth.ActManageIntegrationSettings: {{"POST", "/api/v1/integrations/settings", map[string]any{}}, {"PUT", "/api/v1/integrations/settings/x", map[string]any{}},
		{"DELETE", "/api/v1/integrations/settings/x", nil}},
	auth.ActManageScanner: {{"PUT", "/api/v1/security/scanner/settings", map[string]any{}}, {"POST", "/api/v1/security/scanner/targets", map[string]any{}}},
	auth.ActSetUpScanner:  {{"POST", "/api/v1/security/scanner/codes", map[string]any{}}},
	auth.ActManageReviews: {{"PUT", "/api/v1/security/review-settings", map[string]any{}}},
	auth.ActBlockAddress:  {{"POST", "/api/v1/security/blocks", map[string]any{}}, {"POST", "/api/v1/security/firewalls", map[string]any{}}},
	auth.ActLinkTelegram:  {{"POST", "/api/v1/security/telegram/code", map[string]any{"channel_id": "x"}}},
	auth.ActManageChecks:  {{"POST", "/api/v1/security/checks", map[string]any{}}, {"POST", "/api/v1/security/checks/tests", map[string]any{}}},
	auth.ActManageMembers: {{"PATCH", "/api/v1/members/x", map[string]any{"role": "admin"}},
		{"DELETE", "/api/v1/members/x/two-factor", nil}},
	auth.ActListInvitations:     {{"GET", "/api/v1/invitations", nil}},
	auth.ActSendInvitation:      {{"POST", "/api/v1/invitations", map[string]any{"email": "x@example.com", "role": "admin"}}, {"POST", "/api/v1/invitations/x/resend", nil}},
	auth.ActManageInvitations:   {{"DELETE", "/api/v1/invitations/x", nil}},
	auth.ActCreateLicenseKey:    {{"POST", "/api/v1/license-keys", map[string]any{"name": "x"}}},
	auth.ActManageLicenseKeys:   {{"DELETE", "/api/v1/license-keys/x", nil}},
	auth.ActManageBrowserKeys:   {{"POST", "/api/v1/browser-keys", map[string]any{"name": "x", "service_name": "shop", "origins": []string{"https://shop.example.com"}}}, {"DELETE", "/api/v1/browser-keys/x", nil}},
	auth.ActManageSourceMaps:    {{"POST", "/api/v1/source-maps?app=x&script=x", map[string]any{}}, {"DELETE", "/api/v1/source-maps/x", nil}},
	auth.ActCreateAPIKey:        {{"POST", "/api/v1/api-keys", map[string]any{"name": "x"}}},
	auth.ActCreateWritingAPIKey: {{"POST", "/api/v1/api-keys", map[string]any{"name": "x", "role": "admin"}}},
	auth.ActRevokeAPIKey:        {{"DELETE", "/api/v1/api-keys/x", nil}},
	auth.ActRevokeAnyAPIKey:     {{"DELETE", "/api/v1/api-keys/x", nil}},
	auth.ActManageFleet: {{"PUT", "/api/v1/fleet/policy", map[string]any{}}, {"POST", "/api/v1/fleet/rollback", map[string]any{}},
		{"PUT", "/api/v1/fleet/hosts/x/override", map[string]any{}}},
	auth.ActRequestUpdate:       {{"POST", "/api/v1/version/check", nil}, {"POST", "/api/v1/version/update", map[string]any{}}},
	auth.ActManageQueryLimits:   {{"PUT", "/api/v1/usage/query-limits", map[string]any{}}},
	auth.ActManageDiskSpace:     {{"PUT", "/api/v1/storage/disk/settings", map[string]any{}}, {"DELETE", "/api/v1/storage/disk/settings", nil}},
	auth.ActManageSupportAccess: {{"PUT", "/api/v1/orgs/current/support-access", map[string]any{"duration": "24h"}}, {"DELETE", "/api/v1/orgs/current/support-access", nil}},
	auth.ActDeleteOrganization:  {{"POST", "/api/v1/orgs/current/deletion", map[string]any{"confirm_name": "Org A"}}},
	auth.ActReadOrgExports:      {{"GET", "/api/v1/data-exports", nil}, {"POST", "/api/v1/data-exports", map[string]any{}}},
	auth.ActReadSSO: {{"GET", "/api/v1/sso/connections", nil}, {"GET", "/api/v1/sso/connection", nil}, {"GET", "/api/v1/sso/domains", nil},
		{"GET", "/api/v1/sso/role-mappings", nil}, {"GET", "/api/v1/scim/tokens", nil}},
	auth.ActManageSSO: {{"DELETE", "/api/v1/sso/connections/x", nil}, {"POST", "/api/v1/sso/connections/x/test", nil}, {"POST", "/api/v1/sso/connections/x/test/start", nil},
		{"POST", "/api/v1/sso/connections/x/refresh", nil}, {"POST", "/api/v1/sso/domains", map[string]any{"domain": "x.example"}}, {"PUT", "/api/v1/sso/domains/x", map[string]any{}},
		{"POST", "/api/v1/sso/domains/x/verify", map[string]any{"method": "dns_txt"}}, {"POST", "/api/v1/sso/domains/x/verify", map[string]any{"method": "email"}},
		{"DELETE", "/api/v1/sso/domains/x", nil}, {"DELETE", "/api/v1/scim/tokens/x", nil}},
	auth.ActChangeSSO: {{"POST", "/api/v1/sso/connections", map[string]any{}}, {"PUT", "/api/v1/sso/connections/x", map[string]any{}}, {"PUT", "/api/v1/sso/connection", map[string]any{}},
		{"POST", "/api/v1/sso/connections/x/metadata/accept", map[string]any{"digest": "x"}}, {"PUT", "/api/v1/sso/role-mappings", map[string]any{}},
		{"PUT", "/api/v1/sso/connections/x/role-mappings", map[string]any{}}},
	auth.ActEnforceSSO:       {{"PUT", "/api/v1/sso/enforcement", map[string]any{"enforce": true}}, {"PUT", "/api/v1/sso/connections/x/enforcement", map[string]any{"enforce": true}}},
	auth.ActCreateSCIMToken:  {{"POST", "/api/v1/scim/tokens", map[string]any{"name": "x"}}},
	auth.ActUseOwnAccount:    {{"GET", "/api/v1/sessions", nil}, {"GET", "/api/v1/auth/sso/session", nil}, {"GET", "/api/v1/account/privacy", nil}},
	auth.ActManageOwnAccount: {{"DELETE", "/api/v1/sessions/x", nil}, {"POST", "/api/v1/account/data-exports", nil}, {"POST", "/api/v1/org-deletions/x/cancel", nil}},
	auth.ActProtectOwnAccount: {{"POST", "/api/v1/auth/password", map[string]any{"new_password": "another long password"}}, {"POST", "/api/v1/auth/two-factor", map[string]any{}},
		{"POST", "/api/v1/auth/two-factor/disable", map[string]any{}}, {"POST", "/api/v1/auth/two-factor/recovery-codes", map[string]any{}}},
	auth.ActConfirmTwoFactor:         {{"POST", "/api/v1/auth/two-factor/confirm", map[string]any{"code": "123456"}}},
	auth.ActDeleteOwnAccount:         {{"POST", "/api/v1/account/delete", map[string]any{"confirm_email": "owner@example.com"}}},
	auth.ActOperateScannerPermission: {{"GET", "/api/v1/operator/orgs", nil}, {"POST", "/api/v1/operator/orgs/x/allow-scanner", map[string]any{"reason": "asked"}}},
	auth.ActOperate: {{"GET", "/api/v1/operator/orgs/x", nil}, {"GET", "/api/v1/operator/flags", nil}, {"GET", "/api/v1/operator/support-sessions", nil},
		{"POST", "/api/v1/operator/orgs/x/suspend", map[string]any{"reason": "asked"}}, {"POST", "/api/v1/operator/orgs/x/support-sessions", map[string]any{"reason": "asked"}},
		{"GET", "/api/v1/admin/orgs/x/plan", nil}, {"PUT", "/api/v1/admin/orgs/x/plan", map[string]any{}}, {"GET", "/api/v1/admin/org-deletions", nil},
		{"GET", "/api/v1/admin/deletion-certificates", nil}, {"POST", "/api/v1/admin/org-deletions/x/cancel", nil}, {"GET", "/api/v1/admin/status/incidents", nil}},
}

type noDiskSettings struct{}

func (noDiskSettings) Get(context.Context) (diskspace.Stored, bool, error) {
	return diskspace.Stored{}, false, nil
}
func (noDiskSettings) Put(context.Context, diskspace.Settings, diskspace.Actor) error {
	panic("a refused request got here")
}

// A phone that has not proved itself is refused by the endpoints of every such action, in the words that lead to the proof. The stores behind
// most of them are missing: a request that got past the refusal would not go unnoticed.
func TestADeviceWithoutProofIsRefusedEverywhere(t *testing.T) {
	env, _, fe, fs, _ := newPrivacyEnv(t)
	s := New(config.API{QueryTimeout: time.Second, MaxRows: 1000}, query.New(&recordingConn{}, "openlog", time.Second), env.svc, quietLog(), nil)
	s.SetAccounts(env.svc)
	catalog, err := quota.ParseCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	s.SetUsage(UsageDeps{Catalog: catalog, Store: struct{ UsagePlanStore }{}, QueryLimits: &fakeQueryLimitsStore{}, Reader: &fakeUsageReader{}, Superadmin: func(m string) bool { return m == "owner@example.com" }})
	s.SetPrivacy(PrivacyDeps{Exports: fe, Deletions: &fakeDeletions{}, Grace: time.Hour})
	s.SetStatusPage(StatusPageDeps{Service: fs, Store: fs})
	s.SetSSO(sso.NewService(env.svc, ssomem.New(env.st), sso.Config{PublicURL: "https://openlog.example", SCIMEnabled: true}, quietLog()))
	s.SetFleet(fleet.NewManager(fleettest.NewMemStore(), nil, fleet.ManagerOptions{}))
	s.SetUpdateRequests(&updatereq.MemQueue{}, func(context.Context) error { t.Error("an update check ran"); return nil })
	s.SetDiskSpace(DiskSpaceDeps{Settings: noDiskSettings{}, Snapshot: func(context.Context) (diskspace.Snapshot, bool, error) { return diskspace.Snapshot{}, false, nil }})
	s.SetSourceMaps(&sourcemaps.Service{})
	s.SetSecurity(security.NewStore(nil, ""))
	s.SetScanner(true, nil)
	s.SetBlocking(BlockingDeps{Openlog: func(context.Context, netip.Addr) bool { return false }})
	s.SetTelegram(telegrambot.NewStore(nil, nil))
	s.SetSecurityReviews(aireview.Options{BaseURL: "http://127.0.0.1:1"})
	s.SetOperator(OperatorDeps{Store: operator.Store{}, Catalog: catalog})
	s.SetAlerts(alert.NewManager(nil, alert.ManagerOptions{}))
	s.SetCloudConnect(cloudconnect.NewManager(nil, cloudconnect.ManagerOptions{}))
	s.SetIntegrationSettings(intsettings.NewManager(nil, intsettings.ManagerOptions{}))
	env.h = s.srv.Handler
	phone, _ := deviceLogin(t, env, "Work phone")

	check := func(what string, a auth.Action, x call, want auth.Code) {
		t.Helper()
		rec := phone.do(x.method, x.path, x.body)
		if rec.Code != http.StatusForbidden || errorCodeOf(t, rec.Body.Bytes()) != string(want) {
			t.Errorf("%s, %s: %s %s: %d %s", what, a, x.method, x.path, rec.Code, strings.TrimSpace(rec.Body.String()))
		}
	}
	matrix := auth.Matrix()
	for a, perm := range matrix {
		calls := actionCalls[a]
		if !perm.UserOnly && !perm.StepUp {
			if calls != nil {
				t.Errorf("%s is open to keys", a)
			}
			continue
		}
		if len(calls) == 0 {
			t.Errorf("%s has no request in actionCalls", a)
		}
		for _, x := range calls {
			switch {
			case perm.Device: // as it is
				if rec := phone.do(x.method, x.path, x.body); rec.Code == http.StatusForbidden || rec.Code == http.StatusNotFound || rec.Code >= 500 {
					t.Errorf("%s: %s %s: %d %s", a, x.method, x.path, rec.Code, rec.Body)
				}
			case perm.Fresh:
				check("no proof", a, x, auth.CodeConfirmationRequired)
			default:
				check("no proof", a, x, auth.CodeStepUpRequired)
			}
		}
	}
	// The ten minutes are not enough for what takes a proof each time.
	elevateDevice(t, phone)
	for a, perm := range matrix {
		for _, x := range actionCalls[a] {
			if perm.Fresh {
				check("elevated", a, x, auth.CodeConfirmationRequired)
			}
		}
	}
}

// An operator who is no admin here reads the disks as the operator, which a phone proves first.
func TestOperatorReadsDisksOnADevice(t *testing.T) {
	p := &auth.Principal{Kind: auth.KindDevice, UserID: "u", OrgID: "o", TenantID: "t", Role: auth.RoleViewer, Email: "x@example.com", EmailVerified: true}
	s, _, _ := newUsageServer(t, p)
	s.usage.Superadmin = func(string) bool { return true }
	s.SetDiskSpace(DiskSpaceDeps{Settings: noDiskSettings{}, Snapshot: func(context.Context) (diskspace.Snapshot, bool, error) { return diskspace.Snapshot{}, false, nil }})
	c := &client{t: t, h: s.srv.Handler}
	if rec := c.do("GET", "/api/v1/storage/disk", nil); rec.Code != 403 || errorCodeOf(t, rec.Body.Bytes()) != string(auth.CodeStepUpRequired) {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
	p.ElevatedUntil = time.Now().Add(time.Minute)
	if rec := c.do("GET", "/api/v1/storage/disk", nil); rec.Code != 200 {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}
