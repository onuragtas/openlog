package auth

import "testing"

// A scanner's key sends findings and does nothing else: it is refused every other action, those added later included.
func TestAFindingsWriterKeyCanOnlySendFindings(t *testing.T) {
	key := &Principal{Kind: KindAPIKey, APIKeyID: "k", OrgID: "o", TenantID: "t", Role: RoleFindingsWriter}
	for action := range matrix {
		if err := Authorize(key, action); (err == nil) != (action == ActIngestFindings) {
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
