package auth

import "testing"

// A scanner's key sends findings and does nothing else: it is refused every other action, those added later included.
func TestAFindingsWriterKeyCanOnlySendFindings(t *testing.T) {
	key := &Principal{Kind: KindAPIKey, APIKeyID: "k", OrgID: "o", TenantID: "t", Role: RoleFindingsWriter}
	for action := range matrix {
		if err := Authorize(key, action); (err == nil) != (action == ActIngestFindings || action == ActIngestReports) {
			t.Errorf("%s: %v", action, err)
		}
	}
	if RoleFindingsWriter.Valid() {
		t.Error("it must not be a role a person can have")
	}
	person := *key
	person.Kind = KindSession
	if Authorize(&person, ActIngestFindings) == nil {
		t.Error("the role works outside an API key")
	}
}

func TestSecurityFindingsAreForAdmins(t *testing.T) {
	for _, a := range []Action{ActReadSecurity, ActWriteSecurity, ActIngestFindings} {
		for role, want := range map[Role]bool{RoleViewer: false, RoleMember: false, RoleAdmin: true, RoleOwner: true} {
			if role.Can(a) != want {
				t.Errorf("%s %s = %v", role, a, !want)
			}
		}
	}
}

// The scanner's key takes scans and sends findings; nothing else, and nobody else takes scans.
func TestTheScannersKey(t *testing.T) {
	key := &Principal{Kind: KindAPIKey, APIKeyID: "k", OrgID: "o", TenantID: "t", Role: RoleScanner}
	for action := range matrix {
		if err := Authorize(key, action); (err == nil) != (action == ActIngestFindings || action == ActRunScans) {
			t.Errorf("%s: %v", action, err)
		}
	}
	if RoleScanner.Valid() {
		t.Error("it must not be a role a person can have")
	}
	for _, kind := range []Kind{KindSession, KindDevice, KindAPIKey} {
		for _, role := range []Role{RoleViewer, RoleMember, RoleAdmin, RoleOwner, RoleFindingsWriter} {
			if Authorize(&Principal{Kind: kind, OrgID: "o", TenantID: "t", Role: role}, ActRunScans) == nil {
				t.Errorf("%s %s can take scans", kind, role)
			}
		}
		if kind != KindAPIKey && Authorize(&Principal{Kind: kind, OrgID: "o", TenantID: "t", Role: RoleScanner}, ActRunScans) == nil {
			t.Errorf("the role works for a %s", kind)
		}
	}
	if RoleOwner.Can(ActRunScans) {
		t.Error("an owner can take scans")
	}
	if Authorize(&Principal{Kind: KindAPIKey, OrgID: "o", TenantID: "t", Role: RoleAdmin}, ActManageScanner) == nil {
		t.Error("an API key can add targets")
	}
	for _, kind := range []Kind{KindAPIKey, KindDevice} {
		if Authorize(&Principal{Kind: kind, OrgID: "o", TenantID: "t", Role: RoleAdmin}, ActManageChecks) == nil {
			t.Errorf("a %s can send SQL to a database", kind)
		}
	}
	if Authorize(&Principal{Kind: KindSession, UserID: "u", OrgID: "o", TenantID: "t", Role: RoleAdmin}, ActManageChecks) != nil {
		t.Error("an admin in a browser cannot write custom checks")
	}
}

// The key of an AI tool reads what a viewer key reads and the findings. Every other action is refused, those added later included.
func TestASecurityReaderKeyOnlyReads(t *testing.T) {
	key := &Principal{Kind: KindAPIKey, APIKeyID: "k", OrgID: "o", TenantID: "t", Role: RoleSecurityReader}
	viewer := *key
	viewer.Role = RoleViewer
	for action := range matrix {
		want := Authorize(&viewer, action) == nil || action == ActReadSecurity
		if err := Authorize(key, action); (err == nil) != want {
			t.Errorf("%s: %v", action, err)
		}
	}
	if RoleSecurityReader.Valid() || KeyScope(RoleSecurityReader) != "read" {
		t.Error("it must not be a role a person can have, and its scope is read")
	}
	person := *key
	person.Kind = KindSession
	for _, a := range []Action{ActReadSecurity, ActReadTelemetry} {
		if Authorize(&person, a) == nil {
			t.Errorf("the role works outside an API key for %s", a)
		}
	}
	member := &Principal{Kind: KindSession, OrgID: "o", TenantID: "t", Role: RoleMember}
	if Authorize(member, ActCreateWritingAPIKey) == nil {
		t.Error("a member who may not read findings can create a key that does")
	}
}

// The key of a CI says what it built. Every other action is refused, those added later included.
func TestABuildWriterKeyOnlyAddsBuilds(t *testing.T) {
	key := &Principal{Kind: KindAPIKey, APIKeyID: "k", OrgID: "o", TenantID: "t", Role: RoleBuildWriter}
	for action := range matrix {
		if err := Authorize(key, action); (err == nil) != (action == ActIngestBuilds) {
			t.Errorf("%s: %v", action, err)
		}
	}
	person := *key
	person.Kind = KindSession
	if Authorize(&person, ActIngestBuilds) == nil || RoleBuildWriter.Valid() {
		t.Error("the role works outside an API key")
	}
	for _, role := range []Role{RoleViewer, RoleMember, RoleFindingsWriter, RoleScanner, RoleSecurityReader} {
		if Authorize(&Principal{Kind: KindAPIKey, OrgID: "o", TenantID: "t", Role: role}, ActIngestBuilds) == nil {
			t.Errorf("%s can add builds", role)
		}
	}
}
