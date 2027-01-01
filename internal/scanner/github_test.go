package scanner

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/internal/security"
)

// fakeGitHub answers paths with bodies; a body that starts with a number is a status and a message.
type fakeGitHub struct {
	answers map[string]string
	scopes  string
	asked   []string
	written bool
	limited bool
}

func (f *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p, _ := url.PathUnescape(r.URL.EscapedPath())
	f.asked = append(f.asked, r.URL.RequestURI())
	f.written = f.written || r.Method != http.MethodGet
	if r.Header.Get("Authorization") != "Bearer ghp_x" {
		w.WriteHeader(401)
		return
	}
	w.Header().Set("X-OAuth-Scopes", f.scopes)
	if f.limited {
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.WriteHeader(403)
		_, _ = w.Write([]byte(`{"message":"API rate limit exceeded"}`))
		return
	}
	a, ok := f.answers[p]
	if !ok {
		a = "404 Not Found"
	}
	for code, status := range map[string]int{"403 ": 403, "404 ": 404} {
		if msg, ok := strings.CutPrefix(a, code); ok {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"message":"` + msg + `"}`))
			return
		}
	}
	if r.URL.Query().Get("page") > "1" {
		a = "[]"
	}
	_, _ = w.Write([]byte(a))
}

const repo = `{"full_name":"acme/Shop","default_branch":"main","size":5,"owner":{"login":"acme","type":"Organization"}}`

// goodRepo is a repository with nothing to report.
func goodRepo() map[string]string {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	r := "/repos/acme/Shop"
	return map[string]string{
		"/repos/acme/shop": repo, "/rate_limit": "{}",
		r + "/branches/main/protection":     `{"required_pull_request_reviews":{"required_approving_review_count":1},"allow_force_pushes":{"enabled":false},"allow_deletions":{"enabled":false}}`,
		r + "/rules/branches/main":          `[]`,
		r + "/actions/permissions/workflow": `{"default_workflow_permissions":"read","can_approve_pull_request_reviews":false}`,
		r + "/actions/permissions":          `{"enabled":true,"allowed_actions":"selected"}`,
		r + "/keys":                         `[{"id":1,"title":"ro","read_only":true}]`,
		r + "/hooks":                        `[{"id":1,"active":true,"config":{"url":"https://ci.example.com/h","insecure_ssl":"0","secret":"********"}}]`,
		r + "/collaborators":                `[{"login":"reader","permissions":{"pull":true}}]`,
		r + "/contents/.github/workflows":   `[{"path":".github/workflows/ci.yml","type":"file"},{"path":".github/workflows/README.md","type":"file"}]`,
		r + "/commits":                      `[{"sha":"` + sha + `","author":{"login":"dev"},"commit":{"committer":{"date":"2027-01-01T00:00:00Z"},"verification":{"verified":true}}}]`,
		r + "/commits/" + sha + "/pulls":    `[{"merged_at":"2027-01-01T00:00:00Z"}]`,
		r + "/releases/latest":              `{"tag_name":"v1","assets":[{"name":"shop.tgz","digest":"sha256:1"},{"name":"shop.tgz.sig"}]}`,
	}
}

func TestGitHubRepository(t *testing.T) {
	const r = "/repos/acme/Shop"
	for _, c := range []struct {
		name     string
		change   map[string]string
		want     string
		unfinish string
	}{
		{name: "good"},
		{name: "no protection", change: map[string]string{r + "/branches/main/protection": "404 Branch not protected"}, want: "branch-unprotected:high"},
		{name: "a plan without protection", change: map[string]string{r + "/branches/main/protection": "403 Upgrade to GitHub Pro or make this repository public to enable this feature.",
			r + "/rules/branches/main": "403 Upgrade to GitHub Pro or make this repository public to enable this feature."}, want: "branch-unprotected:high"},
		{name: "a ruleset instead", change: map[string]string{r + "/branches/main/protection": "404 Branch not protected",
			r + "/rules/branches/main": `[{"type":"pull_request","parameters":{"required_approving_review_count":1}},{"type":"non_fast_forward"}]`}},
		{name: "a token that may not see the protection", change: map[string]string{r + "/branches/main/protection": "403 Resource not accessible by personal access token"}, unfinish: "branch protection (1)"},
		{name: "a token that may not know of it", change: map[string]string{r + "/branches/main/protection": "404 Not Found"}, unfinish: "branch protection (1)"},
		{name: "weak protection", change: map[string]string{r + "/branches/main/protection": `{"allow_force_pushes":{"enabled":true}}`}, want: "branch-force-push:medium branch-no-review:medium"},
		{name: "no approval", change: map[string]string{r + "/branches/main/protection": `{"required_pull_request_reviews":{"required_approving_review_count":0}}`}, want: "branch-no-approval:low"},
		{name: "workflow rights", change: map[string]string{r + "/actions/permissions/workflow": `{"default_workflow_permissions":"write","can_approve_pull_request_reviews":true}`,
			r + "/actions/permissions": `{"enabled":true,"allowed_actions":"all"}`}, want: "actions-unrestricted:low workflow-approves:medium workflow-token-writes:medium"},
		{name: "a deploy key", change: map[string]string{r + "/keys": `[{"id":7,"title":"<b>ci</b>","read_only":false}]`}, want: "deploy-key-writes:medium"},
		{name: "webhooks", change: map[string]string{r + "/hooks": `[{"id":1,"active":true,"config":{"url":"http://x.example.com/T0KEN","insecure_ssl":"0"}},{"id":2,"active":true,"config":{"url":"https://y.example.com","insecure_ssl":1,"secret":"*"}},{"id":3,"active":false,"config":{"url":"http://z"}}]`},
			want: "webhook-insecure:high webhook-insecure:high webhook-no-secret:low"},
		{name: "outsiders", change: map[string]string{r + "/collaborators": `[{"login":"Eve","permissions":{"push":true}},{"login":"mallory","permissions":{"admin":true,"push":true}}]`}, want: "outside-collaborator:high outside-collaborator:medium"},
		{name: "a workflow pushed past the review", change: map[string]string{r + "/commits/0123456789abcdef0123456789abcdef01234567/pulls": `[]`}, want: "workflow-unreviewed:high"},
		{name: "a pull request that was not merged", change: map[string]string{r + "/commits/0123456789abcdef0123456789abcdef01234567/pulls": `[{"merged_at":null}]`}, want: "workflow-unreviewed:high"},
		{name: "a workflow where nobody reviews", change: map[string]string{r + "/commits/0123456789abcdef0123456789abcdef01234567/pulls": `[]`, r + "/branches/main/protection": "404 Branch not protected"}, want: "branch-unprotected:high workflow-unreviewed:low"},
		{name: "an unsigned release", change: map[string]string{r + "/releases/latest": `{"tag_name":"v1","assets":[{"name":"shop.tgz","digest":"sha256:1"}]}`}, want: "release-unsigned:low"},
		{name: "an attested release", change: map[string]string{r + "/releases/latest": `{"tag_name":"v1","assets":[{"name":"shop.tgz","digest":"sha256:1"}]}`, r + "/attestations/sha256:1": `{"attestations":[{}]}`}},
		{name: "no release", change: map[string]string{r + "/releases/latest": "404 Not Found"}},
		{name: "hooks out of sight", change: map[string]string{r + "/hooks": "404 Not Found"}, unfinish: "webhooks (1)"},
	} {
		f := &fakeGitHub{answers: goodRepo()}
		for k, v := range c.change {
			f.answers[k] = v
		}
		srv := httptest.NewServer(f)
		list, err := NewGitHub(srv.URL, "ghp_x").Scan(t.Context(), &Job{Ref: "acme/shop"}, func(string, int) {})
		srv.Close()
		var got []string
		for _, x := range list {
			got = append(got, strings.TrimPrefix(x.RuleID, "github.")+":"+x.Severity)
			if strings.Contains(x.Evidence[0].Text+x.Title+x.Item, "T0KEN") {
				t.Errorf("%s: the address of a webhook is a secret: %+v", c.name, x)
			}
		}
		sort.Strings(got)
		var inc *Incomplete
		if strings.Join(got, " ") != c.want || (err != nil) != (c.unfinish != "") || (err != nil && (!errors.As(err, &inc) || !strings.Contains(err.Error(), c.unfinish))) {
			t.Errorf("%s: %v, %v", c.name, got, err)
		}
		if f.written {
			t.Errorf("%s: something was written", c.name)
		}
	}
}

func TestGitHubAccount(t *testing.T) {
	answers := goodRepo()
	answers["/orgs/acme"] = `{"two_factor_requirement_enabled":false,"default_repository_permission":"write"}`
	answers["/orgs/acme/actions/permissions/workflow"] = `{"default_workflow_permissions":"read"}`
	answers["/orgs/acme/hooks"] = `[]`
	answers["/orgs/acme/repos"] = `[` + repo + `,{"full_name":"acme/old","archived":true},{"full_name":"acme/copy","fork":true,"size":1,"default_branch":"main"}]`
	f := &fakeGitHub{answers: answers}
	srv := httptest.NewServer(f)
	defer srv.Close()
	list, err := NewGitHub(srv.URL, "ghp_x").Scan(t.Context(), &Job{Ref: "acme"}, func(string, int) {})
	if got := byRule(list); err != nil || len(got) != 2 || got["github.org-two-factor | acme"].Severity != security.SeverityHigh || got["github.org-base-permission | acme"].RuleID == "" {
		t.Fatalf("%v %v", got, err)
	}
	for _, a := range f.asked {
		if strings.HasPrefix(a, "/repos/acme/old") || strings.HasPrefix(a, "/repos/acme/copy") {
			t.Errorf("%s was asked for", a)
		}
	}
	// A person's account has no organization settings; people they invited are collaborators of theirs.
	answers["/orgs/acme"] = "404 Not Found"
	answers["/users/acme/repos"] = strings.Replace("["+repo+"]", "Organization", "User", 1)
	if list, err = NewGitHub(srv.URL, "ghp_x").Scan(t.Context(), &Job{Ref: "acme"}, func(string, int) {}); err != nil || len(list) != 0 || !strings.Contains(strings.Join(f.asked, " "), "affiliation=direct") {
		t.Fatalf("%v %v", list, err)
	}
	delete(answers, "/users/acme/repos")
	var inc *Incomplete
	if _, err = NewGitHub(srv.URL, "ghp_x").Scan(t.Context(), &Job{Ref: "acme"}, func(string, int) {}); err == nil || errors.As(err, &inc) {
		t.Fatalf("an unknown account: %v", err)
	}
}

func TestGitHubRefusesATokenThatWrites(t *testing.T) {
	for scopes, ok := range map[string]bool{"": true, "read:org": true, "read:org, user:email": true, "repo": false, "read:org, repo": false, "public_repo": false, "workflow": false, "admin:org": false, "delete_repo": false, "something:new": false} {
		f := &fakeGitHub{answers: goodRepo(), scopes: scopes}
		srv := httptest.NewServer(f)
		g := NewGitHub(srv.URL, "ghp_x")
		if st := g.Status(t.Context()); st.Ready != ok {
			t.Errorf("%q: %+v", scopes, st)
		}
		if _, err := g.Scan(t.Context(), &Job{Ref: "acme/shop"}, func(string, int) {}); (err == nil) != ok {
			t.Errorf("%q: %v", scopes, err)
		}
		srv.Close()
	}
}

func TestGitHubRateLimitMakesAPartialScan(t *testing.T) {
	srv := httptest.NewServer(&fakeGitHub{answers: goodRepo(), limited: true})
	defer srv.Close()
	if err := (&githubScan{g: NewGitHub(srv.URL, "ghp_x")}).get(t.Context(), "/rate_limit", nil); !errors.Is(err, errRateLimit) {
		t.Fatal(err)
	}
	var inc *Incomplete
	if !errors.As(endGitHub(errRateLimit), &inc) {
		t.Fatal("not partial")
	}
}

func TestGitHubTokenStaysWithGitHub(t *testing.T) {
	token := ""
	other := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { token = r.Header.Get("Authorization") }))
	defer other.Close()
	srv := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusMovedPermanently))
	defer srv.Close()
	if _, err := NewGitHub(srv.URL, "ghp_x").Scan(t.Context(), &Job{Ref: "acme/shop"}, func(string, int) {}); err == nil || token != "" {
		t.Fatalf("%v, token %q", err, token)
	}
}
