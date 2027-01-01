package scanner

import (
	"encoding/json"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/security"
)

var allFeatures = []string{security.FeatureFacts, security.FeatureLight, security.FeatureNotJudged}

// goodPerson is an account with one private repository and nothing to report, seen by its own token.
func goodPerson() map[string]string {
	a := goodRepo()
	for k, v := range map[string]string{
		"/orgs/dev": "404 Not Found", "/users/dev/repos": `[{"id":11,"full_name":"acme/Shop","default_branch":"main","size":5,"private":true,"owner":{"login":"acme","type":"User"}}]`,
		"/user": `{"login":"Dev","two_factor_authentication":true}`, "/user/emails": `[{"email":"Dev@example.com","primary":true}]`,
		"/users/dev/keys": `[{"id":1,"key":"ssh-ed25519 AAAA"}]`, "/users/dev/ssh_signing_keys": `[{"id":2,"title":"laptop"}]`, "/users/dev/gpg_keys": `[{"id":3,"key_id":"ABCD"}]`,
		"/repos/acme/Shop/traffic/clones":         `{"clones":[]}`,
		"/repos/acme/Shop/dependabot/alerts":      "403 Dependabot alerts are disabled for this repository.",
		"/repos/acme/Shop/code-scanning/alerts":   "404 no analysis found",
		"/repos/acme/Shop/secret-scanning/alerts": "404 Secret scanning is disabled on this repository.",
		"/repos/acme/Shop/contributors":           `[{"login":"dev","contributions":40},{"login":"new","contributions":1}]`,
	} {
		a[k] = v
	}
	return a
}

func scanGitHub(t *testing.T, answers map[string]string, ref string) ([]security.ResultsFinding, *Job, *fakeGitHub, error) {
	t.Helper()
	f := &fakeGitHub{answers: answers}
	srv := httptest.NewServer(f)
	defer srv.Close()
	g := NewGitHub(srv.URL, "ghp_x")
	g.now = func() time.Time { return time.Date(2027, 1, 20, 12, 0, 0, 0, time.UTC) }
	j := &Job{Ref: ref, Features: allFeatures}
	list, err := g.Scan(t.Context(), j, func(string, int) {})
	if f.written {
		t.Error("something was written")
	}
	return list, j, f, err
}

func rulesOf(list []security.ResultsFinding) string {
	var got []string
	for _, x := range list {
		got = append(got, strings.TrimPrefix(x.RuleID, "github.")+":"+x.Severity)
	}
	sort.Strings(got)
	return strings.Join(got, " ")
}

func TestGitHubListsForTheNextScan(t *testing.T) {
	list, j, _, err := scanGitHub(t, goodPerson(), "dev")
	if err != nil || len(list) != 0 || len(j.notJudged) != 0 {
		t.Fatalf("%+v %v %v", list, j.notJudged, err)
	}
	got := map[string]security.ScanFacts{}
	for _, f := range j.facts {
		got[f.Kind] = f
	}
	for kind, want := range map[string]string{"access_key": "1=", "signing_key": "ssh:2= gpg:3=", "email": "dev@example.com=", "repository": "11=private", "deploy_key": "1=read",
		"webhook": "1=ci.example.com", "collaborator": "reader=read", "workflow": ".github/workflows/ci.yml=", "clone_spike": ""} {
		f, ok := got[kind]
		var s []string
		for _, x := range f.Facts {
			s = append(s, x.Key+"="+x.Value)
		}
		if !ok || strings.Join(s, " ") != want || f.Complete != (kind != "clone_spike") {
			t.Errorf("%s: %+v", kind, f)
		}
	}
	// What cannot be read is no empty list: everything in it would be gone, and new when it can be read again.
	a := goodPerson()
	a["/repos/acme/Shop/keys"] = "403 Resource not accessible by personal access token"
	a["/user/emails"] = "404 Not Found"
	_, j, _, err = scanGitHub(t, a, "dev")
	for _, f := range j.facts {
		if f.Kind == "deploy_key" || f.Kind == "email" {
			t.Errorf("%+v was sent", f)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
}

func TestGitHubChecksOfAnAccount(t *testing.T) {
	const r, sha = "/repos/acme/Shop", "0123456789abcdef0123456789abcdef01234567"
	denied := "403 Resource not accessible by personal access token"
	for _, c := range []struct {
		name   string
		change map[string]string
		want   string
	}{
		{"good", nil, ""},
		{"no second factor", map[string]string{"/user": `{"login":"dev","two_factor_authentication":false}`}, "account-two-factor:critical"},
		{"the token of somebody else", map[string]string{"/user": `{"login":"ci-bot"}`}, ""},
		{"Dependabot", map[string]string{r + "/dependabot/alerts": `[
			{"number":1,"dependency":{"package":{"ecosystem":"npm","name":"lodash"},"manifest_path":"package-lock.json","scope":"runtime"},"security_advisory":{"cve_id":"CVE-2021-1","severity":"high"},"security_vulnerability":{"first_patched_version":{"identifier":"4.17.21"}}},
			{"number":2,"dependency":{"package":{"ecosystem":"npm","name":"lodash"}},"security_advisory":{"ghsa_id":"GHSA-1","severity":"critical"}},
			{"number":3,"dependency":{"package":{"ecosystem":"npm","name":"jest"},"scope":"development"},"security_advisory":{"severity":"critical"}},
			{"number":4,"dependency":{"package":{"ecosystem":"npm","name":"qs"}},"security_advisory":{"severity":"medium"}}]`}, "dependabot-alert:critical"},
		{"code scanning", map[string]string{r + "/code-scanning/alerts": `[{"rule":{"id":"js/sqli","security_severity_level":"high"},"tool":{"name":"CodeQL"},"most_recent_instance":{"location":{"path":"a.js","start_line":3}}},
			{"rule":{"id":"js/sqli","security_severity_level":"high"},"tool":{"name":"CodeQL"}},{"rule":{"id":"js/style"},"tool":{"name":"CodeQL"}}]`}, "code-scanning-alert:high"},
		{"secrets", map[string]string{r + "/secret-scanning/alerts": `[{"number":1,"secret_type_display_name":"AWS key","validity":"active","secret":"AKIAVERYSECRET"},{"number":2,"secret_type":"x","secret":"s3cr3t"},{"number":3,"validity":"inactive"}]`},
			"secret-alert:critical secret-alert:high secret-alert:medium"},
	} {
		a := goodPerson()
		for k, v := range c.change {
			a[k] = v
		}
		list, _, f, err := scanGitHub(t, a, "dev")
		if got := rulesOf(list); got != c.want || err != nil {
			t.Errorf("%s: %s, %v", c.name, got, err)
		}
		if b, _ := json.Marshal(list); strings.Contains(string(b), "SECRET") || strings.Contains(string(b), "s3cr3t") {
			t.Errorf("%s: the secret is in %s", c.name, b)
		}
		if asked := strings.Join(f.asked, " "); !strings.Contains(asked, "hide_secret=true") {
			t.Errorf("%s: GitHub was not asked to leave secrets out: %s", c.name, asked)
		}
	}

	// A token that may not read much is one finding that names what it lacks, whatever the number of repositories.
	a := goodPerson()
	a["/users/dev/repos"] = strings.Repeat(strings.TrimSuffix(strings.TrimPrefix(a["/users/dev/repos"], "["), "]")+",", 3)
	a["/users/dev/repos"] = "[" + strings.TrimSuffix(a["/users/dev/repos"], ",") + "]"
	for _, p := range []string{"/keys", "/hooks", "/traffic/clones", "/dependabot/alerts", "/secret-scanning/alerts", "/branches/main/protection"} {
		a[r+p] = denied
	}
	a["/user"] = `{"login":"dev"}`
	list, j, _, err := scanGitHub(t, a, "dev")
	if err != nil || rulesOf(list) != "token-permissions:low" {
		t.Fatalf("%s %v", rulesOf(list), err)
	}
	for _, want := range []string{"Administration: read-only, to read: branch protection, clones, deploy keys", "Webhooks: read-only", "Dependabot alerts: read-only", "Secret scanning alerts: read-only", "read:user"} {
		if !strings.Contains(list[0].Description, want) {
			t.Errorf("%q is not named in %s", want, list[0].Description)
		}
	}
	if got := strings.Join(j.notJudged, " "); !strings.Contains(got, "github.dependabot-alert") || !strings.Contains(got, "github.secret-alert") || !strings.Contains(got, "github.account-two-factor") ||
		strings.Contains(got, "code-scanning") {
		t.Errorf("not judged: %s", got)
	}
	// Alone, what GitHub shows to no fine-grained token is only a note.
	a = goodPerson()
	a["/user"] = `{"login":"dev"}`
	if list, _, _, _ := scanGitHub(t, a, "dev"); rulesOf(list) != "token-permissions:info" {
		t.Errorf("%s", rulesOf(list))
	}

	// Who changed a workflow without a pull request.
	for who, want := range map[string]string{`{"login":"dev"}`: "false", `{"login":"new"}`: "true", `{"login":"nobody"}`: "true", `{"login":"dependabot[bot]","type":"Bot"}`: "true", `null`: "true"} {
		a := goodPerson()
		a[r+"/commits"] = strings.Replace(a[r+"/commits"], `{"login":"dev"}`, who, 1)
		a[r+"/commits/"+sha+"/pulls"] = `[]`
		_, j, _, _ := scanGitHub(t, a, "dev")
		for _, f := range j.facts {
			if f.Kind == security.FactWorkflow && (f.Facts[0].Attributes[security.FactStranger] != want || f.Facts[0].Attributes[security.FactReviewed] != "") {
				t.Errorf("%s: %+v", who, f.Facts[0])
			}
		}
	}
}

func TestGitHubOrganizationMembers(t *testing.T) {
	a := goodPerson()
	a["/orgs/acme"] = `{"two_factor_requirement_enabled":true,"default_repository_permission":"read"}`
	a["/orgs/acme/actions/permissions/workflow"] = `{"default_workflow_permissions":"read"}`
	a["/orgs/acme/hooks"] = `[]`
	a["/orgs/acme/repos"] = a["/users/dev/repos"]
	a["/orgs/acme/members"] = `[{"login":"Ann"}]`
	a["/orgs/acme/installations"] = `{"total_count":1,"installations":[{"id":5,"app_slug":"renovate","repository_selection":"all"}]}`
	list, j, _, err := scanGitHub(t, a, "acme")
	if got := rulesOf(list); got != "member-two-factor:high" || err != nil { // the fake ignores the filter
		t.Fatalf("%s %v", got, err)
	}
	seen := ""
	for _, f := range j.facts {
		if f.Kind == security.FactMember || f.Kind == security.FactApp {
			seen += f.Kind + " " + f.Facts[0].Key + " "
		}
	}
	if seen != "member ann app 5 " {
		t.Fatal(seen)
	}
}

func TestGitHubCloneSpike(t *testing.T) {
	day := func(d, count, uniques int) string {
		b, _ := json.Marshal(map[string]any{"timestamp": time.Date(2027, 1, d, 0, 0, 0, 0, time.UTC), "count": count, "uniques": uniques})
		return string(b)
	}
	for name, c := range map[string]struct {
		days []string
		want int
	}{
		"a CI that clones every day":     {[]string{day(15, 90, 1), day(16, 80, 1), day(17, 95, 1), day(19, 110, 1)}, 0},
		"many strangers":                 {[]string{day(15, 9, 1), day(16, 8, 2), day(17, 9, 1), day(20, 12, 5)}, 1},
		"everything at once":             {[]string{day(15, 2, 1), day(16, 2, 1), day(17, 1, 1), day(19, 60, 1)}, 1},
		"two instead of one":             {[]string{day(15, 2, 1), day(16, 2, 1), day(17, 1, 1), day(19, 3, 2)}, 0},
		"a repository in its first days": {[]string{day(18, 2, 1), day(19, 60, 6)}, 0},
	} {
		a := goodPerson()
		a["/repos/acme/Shop/traffic/clones"] = `{"clones":[` + strings.Join(c.days, ",") + `]}`
		_, j, _, err := scanGitHub(t, a, "dev")
		n := -1
		for _, f := range j.facts {
			if f.Kind == security.FactCloneSpike {
				n = len(f.Facts)
			}
		}
		if n != c.want || err != nil {
			t.Errorf("%s: %d, %v", name, n, err)
		}
	}
}

func TestNextPageStaysWithGitHub(t *testing.T) {
	const base = "https://api.github.com"
	for link, want := range map[string]string{"": "", `<https://api.github.com/x?after=2>; rel="next", <https://api.github.com/x>; rel="first"`: "/x?after=2",
		`<https://evil.example.com/x>; rel="next"`: "", `<https://api.github.com.evil.example.com/x>; rel="next"`: "", `<https://api.github.com/x>; rel="prev"`: ""} {
		if got := nextPage(link, base); got != want {
			t.Errorf("%s: %q", link, got)
		}
	}
}
