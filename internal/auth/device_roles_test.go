package auth

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

// The guarantee a device session rests on: whatever the person's role, a token held by a phone alone is refused every action the matrix marks
// UserOnly, except the few with Permission.Device: members, invitations, keys, source maps, the fleet, backend updates, limits, support access
// and the own account.
//
// Written against the matrix rather than a list of endpoints so that a UserOnly action added later is
// covered the day it is added, which is exactly when nobody would think to extend a list of URLs.
func TestADeviceSessionIsRefusedEveryUserOnlyAction(t *testing.T) {
	dev := &Principal{Kind: KindDevice, UserID: "u1", Email: "owner@example.com",
		OrgID: "o1", TenantID: "t1", Role: RoleOwner}
	browser := &Principal{Kind: KindSession, UserID: "u1", Email: "owner@example.com",
		OrgID: "o1", TenantID: "t1", Role: RoleOwner}

	var checked int
	for action, perm := range matrix {
		if !perm.UserOnly {
			continue
		}
		checked++
		switch err := Allow(dev, perm); {
		case perm.Device:
			if err != nil {
				t.Errorf("%s: %v", action, err)
			}
		case err == nil:
			t.Errorf("%s: a device session was allowed a UserOnly action", action)
		case perm.Fresh && !errors.Is(err, ErrConfirmationRequired), perm.StepUp && !perm.Fresh && !errors.Is(err, ErrStepUpRequired):
			t.Errorf("%s: refused with %q, which does not lead to the proof", action, err)
		case !perm.StepUp && !strings.Contains(err.Error(), "device session"):
			t.Errorf("%s: refused with %q, which does not tell the caller a device cannot do this", action, err)
		}
		// The same person in a browser must still be able to: the restriction is on the envelope, not the user.
		if err := Allow(browser, perm); err != nil {
			t.Errorf("%s: the owner in a browser was refused: %v", action, err)
		}
	}
	if checked == 0 {
		t.Fatal("no UserOnly actions found: the matrix moved and this test now proves nothing")
	}
}

// A device is not a lesser role, it is a different envelope: everything its user's role allows that is not
// UserOnly stays allowed, or the mobile console could not read the telemetry it exists to show. What it proves itself for is below.
func TestADeviceSessionKeepsTheRoleItsUserHas(t *testing.T) {
	for action, perm := range matrix {
		if perm.UserOnly || perm.StepUp || perm.ScannerOnly { // the second is refused to the same person in a browser too
			continue
		}
		dev := &Principal{Kind: KindDevice, UserID: "u1", OrgID: "o1", TenantID: "t1", Role: RoleOwner}
		if err := Allow(dev, perm); err != nil {
			t.Errorf("%s: an owner's device was refused a non-UserOnly action: %v", action, err)
		}
		// And it is still bounded by that role: a viewer's phone is a viewer.
		if perm.Min == RoleOwner {
			viewer := &Principal{Kind: KindDevice, UserID: "u2", OrgID: "o1", TenantID: "t1", Role: RoleViewer}
			if err := Allow(viewer, perm); err == nil {
				t.Errorf("%s: a viewer's device was allowed an owner action", action)
			}
		}
	}
}

// What a phone may do and after which proof is these lists and nothing else (docs/contracts/api.md "Step-up on a device" gives the reason for
// each). An action that is added has to be added here and there.
func TestStepUpOpensOnlyWhatIsListed(t *testing.T) {
	elevated := []Action{ActBlockAddress, ActLinkTelegram, ActManageChecks, ActManageReviews, ActOperateScannerPermission, ActSetUpScanner,
		ActManageScanner, ActManageInvitations, ActManageLicenseKeys, ActManageBrowserKeys, ActManageSourceMaps, ActRevokeAPIKey, ActRevokeAnyAPIKey,
		ActManageFleet, ActRequestUpdate, ActManageQueryLimits, ActManageDiskSpace, ActManageSupportAccess, ActReadOrgExports, ActManageSSO,
		ActManageOwnAccount, ActOperate}
	fresh := []Action{ActManageMembers, ActSendInvitation, ActCreateLicenseKey, ActCreateAPIKey, ActCreateWritingAPIKey, ActDeleteOrganization,
		ActChangeSSO, ActEnforceSSO, ActCreateSCIMToken, ActProtectOwnAccount, ActDeleteOwnAccount}
	// Open to keys as well, which are not asked (D-203).
	withKeys := []Action{ActDirectAlerts, ActManageCloudConnections, ActManageIntegrationSettings}
	asItIs := []Action{ActListInvitations, ActReadSSO, ActUseOwnAccount, ActConfirmTwoFactor}

	until := time.Now().Add(time.Minute)
	owner := func(until time.Time, confirmed bool) *Principal {
		return &Principal{Kind: KindDevice, UserID: "u1", OrgID: "o1", TenantID: "t1", Role: RoleOwner, ElevatedUntil: until, Confirmed: confirmed}
	}
	for action, perm := range matrix {
		if (perm.Fresh || perm.Device) && !perm.UserOnly || perm.Fresh && !perm.StepUp || perm.Device && perm.StepUp {
			t.Errorf("%s: %+v does not mean anything", action, perm)
		}
		if !perm.UserOnly {
			if perm.StepUp != slices.Contains(withKeys, action) {
				t.Errorf("%s: %+v is not what the list says", action, perm)
			}
			if perm.StepUp {
				key := &Principal{Kind: KindAPIKey, APIKeyID: "k1", OrgID: "o1", TenantID: "t1", Role: RoleAdmin}
				admin := &Principal{Kind: KindSession, UserID: "u1", OrgID: "o1", TenantID: "t1", Role: RoleAdmin}
				member := &Principal{Kind: KindDevice, UserID: "u1", OrgID: "o1", TenantID: "t1", Role: RoleMember, ElevatedUntil: until}
				if err := Allow(owner(time.Time{}, false), perm); !errors.Is(err, ErrStepUpRequired) {
					t.Errorf("%s: a device without proof: %v", action, err)
				}
				if a, b, c := Allow(owner(until, false), perm), Allow(key, perm), Allow(admin, perm); a != nil || b != nil || c != nil {
					t.Errorf("%s: an elevated device %v, a key %v, a browser %v", action, a, b, c)
				}
				if err := Allow(member, perm); !errors.Is(err, ErrPermissionDenied) {
					t.Errorf("%s: a proof is no role: %v", action, err)
				}
			}
			continue
		}
		free, window, once := slices.Contains(asItIs, action), slices.Contains(elevated, action), slices.Contains(fresh, action)
		for _, x := range []struct {
			what string
			p    *Principal
			want bool
		}{{"a device", owner(time.Time{}, false), free}, {"an elevated device", owner(until, false), free || window},
			{"a confirmed request", owner(time.Time{}, true), free || window || once}} {
			if err := Allow(x.p, perm); (err == nil) != x.want {
				t.Errorf("%s: %s of an owner: %v, want allowed = %v", action, x.what, err, x.want)
			}
		}
		// A proof is no role, and a key has none even if somebody filled the fields in.
		for _, p := range []*Principal{
			{Kind: KindAPIKey, APIKeyID: "k1", OrgID: "o1", TenantID: "t1", Role: RoleAdmin, ElevatedUntil: until, Confirmed: true},
			{Kind: KindDevice, UserID: "u2", OrgID: "o1", TenantID: "t1", Role: RoleViewer, ElevatedUntil: until, Confirmed: true},
			{Kind: KindDevice, UserID: "u2", OrgID: "o1", TenantID: "t1", Role: RoleViewer},
		} {
			if perm.Min == "" && p.Kind == KindDevice {
				continue // the own account; and who is an operator is not in the matrix
			}
			if err := Allow(p, perm); !errors.Is(err, ErrPermissionDenied) {
				t.Errorf("%s: %s with role %s: %v", action, p.Kind, p.Role, err)
			}
		}
	}
}
