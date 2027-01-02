// Package auth implements user authentication and authorization for the API:
// organizations (tenants), users, roles, sessions, API keys, ingest license
// key management, invitations and the audit log. Persistence is behind the
// Store interface (PostgreSQL in production, see internal/store/postgres).
package auth

import "maps"

// Role is a membership role. Roles are ordered: owner > admin > member > viewer.
// An API key carries a role too (viewer, member or admin; D-133), so one matrix
// below describes what users and keys may do.
type Role string

// Membership roles.
const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
	RoleViewer Role = "viewer"

	// RoleFindingsWriter exists only for API keys (D-161): it may send the results of a security scanner and nothing else, not even
	// read. It has no rank, so every Permission with a minimum role refuses it; Permission.Writer is what lets it in.
	RoleFindingsWriter Role = "findings_writer"

	// RoleScanner exists only for the API key of openlog-scanner (D-162). It may ask for the scan that is due, learning that one target,
	// and send the results of exactly that scan. It is not RoleFindingsWriter with more rights: a build machine's key must not learn what
	// is scanned or start a scan, and the scanner's key must not close the findings of other tools.
	RoleScanner Role = "scanner"

	// RoleSecurityReader exists only for API keys (D-169): it reads what a viewer key reads and the security findings, and changes
	// nothing. It is for tools that analyse findings (openlog-mcp): text inside a finding is chosen by attackers, so the key such a
	// tool holds must not be able to close the finding it is talked into closing.
	RoleSecurityReader Role = "security_reader"

	// RoleBuildWriter exists only for API keys (D-176): a CI says with it what it built and can do nothing else, not even read. It is not
	// RoleFindingsWriter, because what it sends makes findings disappear: a program that a build produced is not reported.
	RoleBuildWriter Role = "build_writer"
)

var roleRank = map[Role]int{RoleViewer: 1, RoleMember: 2, RoleAdmin: 3, RoleOwner: 4}

// Valid reports whether r is a known role.
func (r Role) Valid() bool { return roleRank[r] > 0 }

// AtLeast reports whether r is min or a higher role. Unknown roles never pass.
func (r Role) AtLeast(min Role) bool {
	return r.Valid() && min.Valid() && roleRank[r] >= roleRank[min]
}

// ValidKeyRole reports whether r may be given to an API key. Owner is not a key
// role: the owner-only operations (granting ownership, deleting the
// organization) are account lifecycle and stay with a human.
func (r Role) ValidKeyRole() bool {
	return r == RoleViewer || r == RoleMember || r == RoleAdmin || r.machineOnly()
}

// machineOnly reports whether r is one of the roles that only an API key can have and that have no rank.
func (r Role) machineOnly() bool {
	return r == RoleFindingsWriter || r == RoleScanner || r == RoleSecurityReader || r == RoleBuildWriter
}

// MayHoldKey reports whether somebody with role r may have an API key with role key. A key keeps its role when its creator loses
// theirs, so keys above it are revoked with the demotion; otherwise the person would keep by key what was taken from them.
// The roles without a rank can only be given by an admin.
func (r Role) MayHoldKey(key Role) bool {
	if !key.ValidKeyRole() || key == RoleViewer {
		return true // an unknown role acts as a viewer
	}
	if key.machineOnly() {
		return r.AtLeast(RoleAdmin)
	}
	return r.AtLeast(key)
}

// KeyRoles are the roles an API key can have.
var KeyRoles = []Role{RoleViewer, RoleMember, RoleAdmin, RoleFindingsWriter, RoleScanner, RoleSecurityReader, RoleBuildWriter}

// Action is something a principal can do inside an organization.
type Action string

// Actions checked by the management API.
const (
	ActReadTelemetry     Action = "telemetry.read"
	ActReadOrg           Action = "org.read"
	ActUpdateOrg         Action = "org.update"
	ActListMembers       Action = "members.list"
	ActManageMembers     Action = "members.manage"
	ActManageInvitations Action = "invitations.manage"
	// ActListInvitations is apart from managing them because a phone may look without a step-up; ActSendInvitation because what it makes lets
	// somebody in long after the step-up.
	ActListInvitations   Action = "invitations.list"
	ActSendInvitation    Action = "invitations.send"
	ActListLicenseKeys   Action = "license_keys.list"
	ActManageLicenseKeys Action = "license_keys.manage"
	ActCreateLicenseKey  Action = "license_keys.create"
	// Browser keys of the RUM SDK (rum.md §3). Listing one reveals nothing secret — the value is public
	// by construction — but creating one mints a credential, so it stays with a human like every other
	// credential operation.
	ActListBrowserKeys   Action = "browser_keys.list"
	ActManageBrowserKeys Action = "browser_keys.manage"
	// Uploading crash symbols (mobile-crash.md §3).
	ActManageSymbols Action = "symbols.manage"
	// Deleting one person's analytics data (analytics.md §7).
	ActEraseAnalytics Action = "analytics.erase"
	// A source map is not a credential, but uploading one decides how every browser stack of an
	// application reads, so it is managed like the key that produced those stacks (rum.md §8).
	ActListSourceMaps   Action = "source_maps.list"
	ActManageSourceMaps Action = "source_maps.manage"
	ActListAPIKeys      Action = "api_keys.list"
	ActCreateAPIKey     Action = "api_keys.create"
	// ActCreateWritingAPIKey is creating a key whose role is more than viewer (admin, owner; D-133).
	ActCreateWritingAPIKey Action = "api_keys.create_writing"
	ActRevokeAPIKey        Action = "api_keys.revoke"
	ActRevokeAnyAPIKey     Action = "api_keys.revoke_any"
	ActReadAudit           Action = "audit.read"
	ActReadFleet           Action = "fleet.read"
	ActManageFleet         Action = "fleet.manage"
	// ActRequestUpdate is "Check now" / "Update now" of the backend (installation-wide; the API also
	// refuses it when OPENLOG_SIGNUP_ENABLED=true, where organization admins are not operators).
	ActRequestUpdate Action = "updates.request"
	// Alerting (docs/contracts/alerting.md §7): members write their own rules and mutes and work on incidents;
	// admins change any rule or mute and manage channels.
	ActReadAlerts   Action = "alerts.read"
	ActWriteAlerts  Action = "alerts.write"
	ActManageAlerts Action = "alerts.manage"
	// ActDirectAlerts is where alerts go: channels, routing rules and calendars. Apart from ActManageAlerts, because a phone proves itself for it.
	ActDirectAlerts Action = "alerts.direct"

	// APM error inbox workflow (docs/contracts/apm.md §3.4): status, assignee, comments; managing deletes any comment.
	ActWriteAPMErrors  Action = "apm_errors.write"
	ActManageAPMErrors Action = "apm_errors.manage"

	// Dashboards and saved views: members create and change their own, admins change any (api.md "Roles").
	ActWriteDashboards  Action = "dashboards.write"
	ActManageDashboards Action = "dashboards.manage"
	ActWriteSavedViews  Action = "saved_views.write"
	ActManageSavedViews Action = "saved_views.manage"

	// ActArrangeOverview is the order of the sections on one's own start page (D-205). A key has no such page.
	ActArrangeOverview Action = "overview.arrange"

	// Service level objectives and synthetic checks (slo.md, api.md "Synthetic monitoring").
	ActWriteSLOs       Action = "slos.write"
	ActWriteSynthetics Action = "synthetics.write"

	// Integration settings (docs/contracts/integrations.md).
	ActReadIntegrationSettings   Action = "integration_settings.read"
	ActManageIntegrationSettings Action = "integration_settings.manage"

	// Cloud connections (api.md "Cloud connections", D-135). Reading one is reading configuration, like an
	// integration setting; changing one stores cloud provider credentials and spends money at the provider,
	// so it needs an admin.
	ActReadCloudConnections   Action = "cloud_connections.read"
	ActManageCloudConnections Action = "cloud_connections.manage"

	// ActManageQueryLimits is the organization's own query limits (usage.go, D-080).
	ActManageQueryLimits Action = "query_limits.manage"
	// ActReadDiskSpace and ActManageDiskSpace cover how full the ClickHouse disks are and the levels they are
	// reported at (diskspace.go). These are the operator's disks rather than a tenant's data, so reading them
	// takes an admin and changing them an owner.
	ActReadDiskSpace Action = "disk_space.read"
	// ActReadInstallation is the settings of the installation (heartbeat, backups, who is told). Changing them is ActRequestUpdate.
	ActReadInstallation Action = "installation.read"
	ActManageDiskSpace  Action = "disk_space.manage"
	// ActExportUsage is the usage report export (usage.go, D-079).
	ActExportUsage Action = "usage.export"
	// ActManageSupportAccess grants or revokes openlog operators' support access (operator.go, D-106).
	ActManageSupportAccess Action = "support_access.manage"
	// ActDeleteOrganization schedules or cancels deletion of the organization (privacy.go, D-107).
	ActDeleteOrganization Action = "organization.delete"
	// ActReadOrgExports reads the organization's data exports (privacy.go, D-107).
	ActReadOrgExports Action = "org_exports.read"

	// Security findings (docs/contracts/security.md §3, D-161). They say where an organization is weak, so reading them is a permission
	// of its own that a viewer or member does not have. Writing is acknowledging, accepting, resolving, rules and settings.
	ActReadSecurity  Action = "security.read"
	ActWriteSecurity Action = "security.write"
	// ActIngestFindings is sending the results of an external scanner.
	ActIngestFindings Action = "security.ingest"
	// ActIngestReports is sending a DMARC report (dmarc.md). Unlike ActIngestFindings it is not for the scanner's key.
	ActIngestReports Action = "security.reports.ingest"
	// ActIngestBuilds is saying what a CI built (program-origin.md).
	ActIngestBuilds Action = "security.builds.ingest"
	// ActManageScanner is choosing what openlog-scanner looks at, when, and agreeing to it (scanner.md §2). Signed-in people only: a
	// target is a machine that programs will be run against.
	ActManageScanner Action = "security.scanner.manage"
	// ActSetUpScanner is connecting and removing scanners and the settings they take from the console (scanner.md §9). It is apart from
	// ActManageScanner because a phone may do it after a step-up and may still not choose what is scanned.
	ActSetUpScanner Action = "security.scanner.setup"
	// ActManageReviews is switching reviews with AI on, agreeing to what they send, and the key that pays for them
	// (security-review.md §2). Signed-in people only, like the scanner.
	ActManageReviews Action = "security.review.manage"
	// ActBlockAddress is approving a block at the firewall and setting up firewalls (docs/contracts/blocking.md §3, D-178). Never a key, and
	// a phone only after a step-up: whoever holds one could otherwise shut people out. Ending a block is ActWriteSecurity.
	ActBlockAddress Action = "security.block"
	// ActLinkTelegram is linking the caller's own Telegram account, which can then acknowledge findings (alerting.md §5.3). A key has none.
	ActLinkTelegram Action = "security.telegram.link"
	// ActManageChecks is writing custom checks and trying their queries (custom-checks.md §7). Signed-in people only: the query runs on a
	// database of the organization, and who tries it sees rows. Switching a check off is ActWriteSecurity.
	ActManageChecks Action = "security.checks.manage"
	// ActRunScans is what openlog-scanner itself does. No person and no other key can, not even an admin's: taking a scan opens the time in
	// which its connections are not reported.
	ActRunScans Action = "security.scanner.run"

	// ActOperateScannerPermission is allowing an organization to use the scanner (operator.go, D-171) or the installation's reviewer (D-184). Who is an operator is not a role; the
	// handler looks that up. This only says what kind of caller may.
	ActOperateScannerPermission Action = "operator.scanner_permission"
	// ActOperate is the operator console: organizations, support sessions, flags (operator.go, D-105). Likewise only what kind of caller may.
	ActOperate Action = "operator.console"

	// ActManageOwnAccount is everything a principal does to its own account rather than to an
	// organization: sign out, change the password or language, list and revoke sessions, export
	// or delete personal data. It needs no membership, and no API key can do it.
	ActManageOwnAccount Action = "account.manage"
	// ActUseOwnAccount is the part of it that a phone does without a step-up: seeing one's sessions, the language, the verification e-mail.
	ActUseOwnAccount Action = "account.use"
	// ActProtectOwnAccount is how the account is protected: password, second factor, recovery codes.
	ActProtectOwnAccount Action = "account.protect"
	// ActConfirmTwoFactor finishes a setup that ActProtectOwnAccount began. It takes a code of the new secret, which only the answer to that
	// has shown, so a phone is not asked to prove itself a second time.
	ActConfirmTwoFactor Action = "account.two_factor_confirm"
	ActDeleteOwnAccount Action = "account.delete"

	// Single sign-on, domains and SCIM (internal/sso): how people get in. Changing a connection or its roles and making a SCIM token is
	// apart, because it goes on letting people in.
	ActReadSSO         Action = "sso.read"
	ActManageSSO       Action = "sso.manage"
	ActChangeSSO       Action = "sso.change"
	ActEnforceSSO      Action = "sso.enforce"
	ActCreateSCIMToken Action = "scim_tokens.create"
)

// Permission is what one operation requires.
type Permission struct {
	// Min is the minimum membership role; "" for operations that need no organization.
	Min Role
	// UserOnly refuses API keys whatever their role: operations on identity and credentials
	// (members, invitations, keys), on the caller's own account, and on the machines of the
	// installation (fleet rollouts, backend updates) are for signed-in people.
	UserOnly bool
	// FindingsWriter also admits an API key with RoleFindingsWriter.
	FindingsWriter bool
	// BuildWriter also admits an API key with RoleBuildWriter.
	BuildWriter bool
	// Scanner also admits an API key with RoleScanner, and ScannerOnly nobody else.
	Scanner     bool
	ScannerOnly bool
	// SecurityReader also admits an API key with RoleSecurityReader. Without it such a key gets what a viewer key gets.
	SecurityReader bool
	// StepUp lets a device session do a UserOnly operation after the person has proved themselves again on it (elevation.go, D-181, D-198).
	// Without UserOnly an API key may do the operation as before and only the device session is asked: a key was given that power on purpose, a
	// stolen phone was not (D-203). Off unless it is set here: a new UserOnly action stays with the browser until somebody decides otherwise and writes the reason into
	// docs/contracts/api.md "Step-up on a device".
	StepUp bool
	// Fresh, with StepUp: the proof is asked for every single time and not once in ten minutes. For what makes something that outlives them
	// (a key, an invitation, a role) or changes how the account is protected: a phone taken out of a hand is often still elevated.
	Fresh bool
	// Device lets a device session do a UserOnly operation as it is: reading what the person may see, which a key may not, and little else.
	Device bool
}

// matrix is the permission matrix (docs/contracts/api.md "Roles"). It is the only
// description of who may do what: Allow below is the single decision every handler
// goes through, and nothing else compares a principal's Kind or Role.
var matrix = map[Action]Permission{
	// Reads and organization configuration: an API key may do these with a role that allows them.
	ActReadTelemetry:             {Min: RoleViewer},
	ActReadOrg:                   {Min: RoleViewer},
	ActListMembers:               {Min: RoleViewer},
	ActListLicenseKeys:           {Min: RoleMember},
	ActListBrowserKeys:           {Min: RoleMember},
	ActListSourceMaps:            {Min: RoleMember},
	ActListAPIKeys:               {Min: RoleMember},
	ActReadAudit:                 {Min: RoleAdmin},
	ActReadFleet:                 {Min: RoleViewer},
	ActReadAlerts:                {Min: RoleViewer},
	ActReadIntegrationSettings:   {Min: RoleViewer},
	ActReadCloudConnections:      {Min: RoleViewer},
	ActUpdateOrg:                 {Min: RoleAdmin},
	ActWriteAlerts:               {Min: RoleMember},
	ActManageAlerts:              {Min: RoleAdmin},
	ActDirectAlerts:              {Min: RoleAdmin, StepUp: true},
	ActWriteAPMErrors:            {Min: RoleMember},
	ActManageAPMErrors:           {Min: RoleAdmin},
	ActWriteDashboards:           {Min: RoleMember},
	ActManageDashboards:          {Min: RoleAdmin},
	ActWriteSavedViews:           {Min: RoleMember},
	ActManageSavedViews:          {Min: RoleAdmin},
	ActArrangeOverview:           {Min: RoleViewer, UserOnly: true, Device: true},
	ActWriteSLOs:                 {Min: RoleMember},
	ActWriteSynthetics:           {Min: RoleMember},
	ActManageIntegrationSettings: {Min: RoleAdmin, StepUp: true},
	ActManageCloudConnections:    {Min: RoleAdmin, StepUp: true},
	ActExportUsage:               {Min: RoleAdmin},
	// Not user-only: this is usually an application's backend answering a data subject request.
	ActEraseAnalytics: {Min: RoleAdmin},
	// Not user-only either: the caller is a build machine.
	ActManageSymbols: {Min: RoleAdmin},

	ActReadSecurity:  {Min: RoleAdmin, SecurityReader: true},
	ActWriteSecurity: {Min: RoleAdmin},
	// The caller is a scanner or a build machine, usually with a key that can do nothing else.
	ActIngestFindings: {Min: RoleAdmin, FindingsWriter: true, Scanner: true},
	ActIngestReports:  {Min: RoleAdmin, FindingsWriter: true},
	ActIngestBuilds:   {Min: RoleAdmin, BuildWriter: true},
	ActManageScanner:  {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActSetUpScanner:   {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActManageReviews:  {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActBlockAddress:   {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActLinkTelegram:   {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActManageChecks:   {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActRunScans:       {Min: RoleOwner, Scanner: true, ScannerOnly: true},

	// Identity, credentials and the installation itself: signed-in users only, on a device after a step-up.
	ActManageMembers:       {Min: RoleAdmin, UserOnly: true, StepUp: true, Fresh: true},
	ActListInvitations:     {Min: RoleAdmin, UserOnly: true, Device: true},
	ActSendInvitation:      {Min: RoleAdmin, UserOnly: true, StepUp: true, Fresh: true},
	ActManageInvitations:   {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActCreateLicenseKey:    {Min: RoleAdmin, UserOnly: true, StepUp: true, Fresh: true},
	ActManageLicenseKeys:   {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActManageBrowserKeys:   {Min: RoleAdmin, UserOnly: true, StepUp: true}, // not Fresh: the value is public, in every page that uses it
	ActManageSourceMaps:    {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActCreateAPIKey:        {Min: RoleMember, UserOnly: true, StepUp: true, Fresh: true},
	ActCreateWritingAPIKey: {Min: RoleAdmin, UserOnly: true, StepUp: true, Fresh: true},
	ActRevokeAPIKey:        {Min: RoleMember, UserOnly: true, StepUp: true},
	ActRevokeAnyAPIKey:     {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActManageFleet:         {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActRequestUpdate:       {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActManageQueryLimits:   {Min: RoleOwner, UserOnly: true, StepUp: true},
	ActReadDiskSpace:       {Min: RoleAdmin},
	ActReadInstallation:    {Min: RoleAdmin},
	ActManageDiskSpace:     {Min: RoleOwner, UserOnly: true, StepUp: true},
	ActManageSupportAccess: {Min: RoleOwner, UserOnly: true, StepUp: true},
	ActDeleteOrganization:  {Min: RoleOwner, UserOnly: true, StepUp: true, Fresh: true},
	ActReadOrgExports:      {Min: RoleOwner, UserOnly: true, StepUp: true},
	ActReadSSO:             {Min: RoleAdmin, UserOnly: true, Device: true},
	ActManageSSO:           {Min: RoleAdmin, UserOnly: true, StepUp: true},
	ActChangeSSO:           {Min: RoleAdmin, UserOnly: true, StepUp: true, Fresh: true},
	ActEnforceSSO:          {Min: RoleOwner, UserOnly: true, StepUp: true, Fresh: true},
	ActCreateSCIMToken:     {Min: RoleAdmin, UserOnly: true, StepUp: true, Fresh: true},
	ActUseOwnAccount:       {UserOnly: true, Device: true},
	ActManageOwnAccount:    {UserOnly: true, StepUp: true},
	ActProtectOwnAccount:   {UserOnly: true, StepUp: true, Fresh: true},
	ActConfirmTwoFactor:    {UserOnly: true, Device: true},
	ActDeleteOwnAccount:    {UserOnly: true, StepUp: true, Fresh: true},

	ActOperateScannerPermission: {UserOnly: true, StepUp: true},
	ActOperate:                  {UserOnly: true, StepUp: true},
}

// Matrix returns a copy of the permission matrix, for tests that have to look at every action.
func Matrix() map[Action]Permission { return maps.Clone(matrix) }

// Can reports whether role r may perform a, by role rank alone. Unknown actions
// and actions that need no organization are denied; callers that authorize a
// request use Authorize, which also applies Permission.UserOnly.
func (r Role) Can(a Action) bool {
	perm, ok := matrix[a]
	return ok && perm.Min != "" && !perm.ScannerOnly && r.AtLeast(perm.Min)
}

// Allow is the single authorization decision of the API: it reports whether p
// may perform an operation that requires perm. Every handler goes through it
// (directly or through Authorize), so a principal's kind and role are compared
// in exactly one place.
//
// Errors: ErrUnauthenticated (no principal), ErrPermissionDenied, ErrStepUpRequired and ErrConfirmationRequired (a device session that could do
// this after the person proves themselves again, for ten minutes or for this request; the role is checked before, so nobody is asked for a
// password in vain).
func Allow(p *Principal, perm Permission) error {
	if p == nil {
		return unauthenticated("missing credentials")
	}
	var granted error // the answer once the role allows it
	if (perm.UserOnly && p.Kind != KindSession) || (perm.StepUp && p.Kind == KindDevice) {
		switch {
		case p.Kind != KindDevice:
			return denied("this operation requires a signed-in user; API keys cannot perform it")
		case perm.Device:
		case !perm.StepUp:
			return denied("this operation requires a signed-in browser session; a device session cannot perform it")
		case perm.Fresh && !p.Confirmed:
			granted = errConfirmationRequired
		case !p.Elevated():
			granted = errStepUpRequired
		}
	}
	if perm.Min == "" {
		return granted
	}
	if !p.HasOrg() {
		return denied("you are not a member of any organization")
	}
	if perm.FindingsWriter && p.Kind == KindAPIKey && p.Role == RoleFindingsWriter {
		return nil
	}
	if perm.BuildWriter && p.Kind == KindAPIKey && p.Role == RoleBuildWriter {
		return nil
	}
	if perm.Scanner && p.Kind == KindAPIKey && p.Role == RoleScanner {
		return nil
	}
	if p.Kind == KindAPIKey && p.Role == RoleSecurityReader && (perm.SecurityReader || RoleViewer.AtLeast(perm.Min)) {
		return nil
	}
	if perm.ScannerOnly {
		return denied("only the API key of openlog-scanner (role scanner) can do this")
	}
	if !p.Role.AtLeast(perm.Min) {
		if p.Kind == KindAPIKey {
			return denied("this API key's role (" + string(p.Role) + ") does not allow this operation")
		}
		return denied("your role (" + string(p.Role) + ") does not allow this operation")
	}
	return granted
}

// Authorize reports whether p may perform a, using the permission matrix.
// Unknown actions are denied.
func Authorize(p *Principal, a Action) error {
	perm, ok := matrix[a]
	if !ok {
		return denied("this operation is not allowed")
	}
	return Allow(p, perm)
}

// CanAssign reports whether actor may give target the role to (or change a
// member whose current role is from). Only owners can grant or take away the
// owner role; admins manage admin, member and viewer.
func CanAssign(actor, from, to Role) bool {
	if !actor.Can(ActManageMembers) || !to.Valid() {
		return false
	}
	if from == RoleOwner || to == RoleOwner {
		return actor == RoleOwner
	}
	return true
}
