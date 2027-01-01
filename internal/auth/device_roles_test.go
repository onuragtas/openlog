package auth

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

// The guarantee a device session rests on: whatever the person's role, a token held by a phone is refused
// every action the matrix marks UserOnly -- members, invitations, license and API and browser keys, source
// maps, the fleet, backend updates, query limits, disk space, support access and own-account management.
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
		if err := Allow(dev, perm); err == nil {
			t.Errorf("%s: a device session was allowed a UserOnly action", action)
		} else if perm.StepUp {
			if !errors.Is(err, ErrStepUpRequired) {
				t.Errorf("%s: refused with %q, which does not lead to the step-up", action, err)
			}
		} else if !strings.Contains(err.Error(), "device session") {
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
// UserOnly stays allowed, or the mobile console could not read the telemetry it exists to show.
func TestADeviceSessionKeepsTheRoleItsUserHas(t *testing.T) {
	for action, perm := range matrix {
		if perm.UserOnly || perm.ScannerOnly { // the second is refused to the same person in a browser too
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

// What a step-up opens is this list and nothing else (docs/contracts/api.md "Step-up on a device" gives the reason for each). An action that is
// added to it has to be added here and there.
func TestStepUpOpensOnlyWhatIsListed(t *testing.T) {
	listed := []Action{ActBlockAddress, ActLinkTelegram, ActManageChecks, ActManageReviews, ActOperateScannerPermission, ActSetUpScanner}
	until := time.Now().Add(time.Minute)
	dev := &Principal{Kind: KindDevice, UserID: "u1", OrgID: "o1", TenantID: "t1", Role: RoleOwner, ElevatedUntil: until}
	for action, perm := range matrix {
		if perm.StepUp && !perm.UserOnly {
			t.Errorf("%s: StepUp means nothing without UserOnly", action)
		}
		if !perm.UserOnly {
			continue
		}
		want := slices.Contains(listed, action)
		if err := Allow(dev, perm); (err == nil) != want {
			t.Errorf("%s: an elevated device of an owner: %v, want allowed = %v", action, err, want)
		}
		if !want {
			continue
		}
		// An elevation is no role, and a key has none even if somebody filled the field in.
		for _, p := range []*Principal{
			{Kind: KindAPIKey, APIKeyID: "k1", OrgID: "o1", TenantID: "t1", Role: RoleAdmin, ElevatedUntil: until},
			{Kind: KindDevice, UserID: "u2", OrgID: "o1", TenantID: "t1", Role: RoleMember, ElevatedUntil: until},
			{Kind: KindDevice, UserID: "u2", OrgID: "o1", TenantID: "t1", Role: RoleMember},
		} {
			if perm.Min == "" && p.Kind == KindDevice {
				continue // who is an operator is not in the matrix
			}
			if err := Allow(p, perm); !errors.Is(err, ErrPermissionDenied) {
				t.Errorf("%s: %s with role %s: %v", action, p.Kind, p.Role, err)
			}
		}
	}
}
