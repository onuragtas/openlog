package scanner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
)

// GitHub audits an account or a repository through the REST API with a token that can only read. What the token may not see is one finding that names the
// missing permissions, and the findings about it stay as they are: "not allowed to look" must not read as "nothing wrong". What openlog compares with the
// scan before, and GitHub's own alerts, are in github_watch.go.
type GitHub struct {
	base, token string
	http        *http.Client
	now         func() time.Time // nil = the time
}

func (g *GitHub) clock() time.Time {
	if g.now != nil {
		return g.now()
	}
	return time.Now()
}

// NewGitHub creates the engine.
func NewGitHub(base, token string) *GitHub {
	return &GitHub{base: base, token: token, http: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		// A renamed repository answers with a redirect. Nobody else gets the token.
		if len(via) > 3 || req.URL.Host != via[0].URL.Host || req.URL.Scheme != via[0].URL.Scheme {
			return http.ErrUseLastResponse
		}
		return nil
	}}}
}

// Status implements Engine.
func (g *GitHub) Status(ctx context.Context) security.ScannerEngine {
	e := security.ScannerEngine{Name: "GitHub API", Version: githubAPIVersion}
	if err := (&githubScan{g: g}).get(ctx, "/rate_limit", nil); err != nil {
		e.Error = err.Error()
		return e
	}
	e.Ready = true
	return e
}

const (
	githubAPIVersion = "2022-11-28"
	maxRepositories  = 300
	maxWorkflows     = 50
)

// readOnlyScopes are the scopes of a classic token that change nothing. "repo", which a classic token needs for private repositories, is
// not one of them: a fine-grained token is.
var readOnlyScopes = []string{"read:org", "read:user", "user:email", "read:packages", "read:project", "read:public_key", "read:repo_hook", "read:audit_log", "read:enterprise",
	"read:gpg_key", "read:ssh_signing_key", "read:discussion", "read:network_configurations"}

type githubError struct {
	status  int
	message string
}

func (e *githubError) Error() string {
	return fmt.Sprintf("GitHub answered %d: %s", e.status, e.message)
}

func githubStatus(err error) int {
	var ge *githubError
	if errors.As(err, &ge) {
		return ge.status
	}
	return 0
}

var errRateLimit = errors.New("the rate limit of the GitHub API is used up")

// githubScan is one audit.
type githubScan struct {
	g      *GitHub
	list   []security.ResultsFinding
	unseen map[string]int // what the token may not read -> in how many places
	cut    map[string]int // lists that are too long to be read to their end
	org    bool           // the account is an organization
	more   bool           // also what came with D-187
	next   string         // the next page of the last answer, by its Link header
	facts  []security.ScanFacts
}

func (s *githubScan) get(ctx context.Context, path string, out any) error {
	for try := 0; ; try++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.g.base+path, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+s.g.token)
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", githubAPIVersion)
		req.Header.Set("User-Agent", "openlog-scanner")
		res, err := s.g.http.Do(req)
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
		res.Body.Close()
		if err != nil {
			return err
		}
		s.next = nextPage(res.Header.Get("Link"), s.g.base)
		for _, scope := range strings.Split(res.Header.Get("X-OAuth-Scopes"), ",") {
			if scope = strings.TrimSpace(scope); scope != "" && !slices.Contains(readOnlyScopes, scope) {
				return fmt.Errorf("the GitHub token can write (scope %s); use a fine-grained token with read-only permissions", security.Clean(scope, 50))
			}
		}
		if res.StatusCode == http.StatusOK {
			if out == nil {
				return nil
			}
			return json.Unmarshal(data, out)
		}
		var e struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(data, &e)
		wait, _ := strconv.Atoi(res.Header.Get("Retry-After"))
		limited := res.Header.Get("X-RateLimit-Remaining") == "0" || wait > 0
		switch {
		case (res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusTooManyRequests) && limited:
			if wait == 0 || wait > 120 || try >= 3 {
				return errRateLimit
			}
		case res.StatusCode >= 500 && try < 3:
			wait = 2 << try
		default:
			return &githubError{res.StatusCode, security.Clean(e.Message, 200)}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(wait) * time.Second):
		}
	}
}

// all reads every page of a list.
func all[T any](ctx context.Context, s *githubScan, path string, most int) ([]T, error) {
	var out []T
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	for page := 1; ; page++ {
		var part []T
		if err := s.get(ctx, path+sep+"per_page=100&page="+strconv.Itoa(page), &part); err != nil {
			return out, err
		}
		out = append(out, part...)
		if len(part) < 100 {
			return out, nil
		}
		if len(out) >= most {
			return out[:most], incomplete("only the first %d entries of %s were read", most, path)
		}
	}
}

// fatal separates an answer that ends the scan from one that only hides something; what names what is hidden.
func (s *githubScan) fatal(what string, err error) error {
	var inc *Incomplete
	switch status := githubStatus(err); {
	case err == nil:
		return nil
	case errors.As(err, &inc):
		if s.cut == nil {
			s.cut = map[string]int{}
		}
		s.cut[what]++
		return nil
	case status == http.StatusForbidden || status == http.StatusNotFound:
		if s.unseen == nil {
			s.unseen = map[string]int{}
		}
		s.unseen[what]++
		return nil
	}
	return err
}

func (s *githubScan) add(rule, severity, title, item, fix, evidence string, attrs map[string]string) {
	s.list = append(s.list, security.ResultsFinding{RuleID: "github." + rule, Severity: severity, Title: title, Item: item, Remediation: fix,
		Evidence: []security.ResultsEvidence{{Text: evidence, Attributes: attrs}}})
}

type githubRepo struct {
	ID            int64  `json:"id"`
	FullName      string `json:"full_name"`
	DefaultBranch string `json:"default_branch"`
	Private       bool   `json:"private"`
	Archived      bool   `json:"archived"`
	Disabled      bool   `json:"disabled"`
	Fork          bool   `json:"fork"`
	Size          int    `json:"size"`
	Owner         struct {
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"owner"`
}

// Scan implements Engine.
func (g *GitHub) Scan(ctx context.Context, j *Job, report func(string, int)) ([]security.ResultsFinding, error) {
	ref, err := scantarget.GitHub(j.Ref)
	if err != nil {
		return nil, err
	}
	// An older openlog has no use for the lists and would take a permission that is missing for these checks for a scan that failed.
	s := &githubScan{g: g, more: j.knows(security.FeatureNotJudged)}
	defer func() { j.facts = s.facts }()
	var repos []githubRepo
	if strings.Contains(ref, "/") {
		var r githubRepo
		if err := s.get(ctx, "/repos/"+ref, &r); err != nil {
			return nil, fmt.Errorf("cannot read the repository: %w", err)
		}
		repos = []githubRepo{r}
	} else {
		report("reading the account", 1)
		if repos, err = s.account(ctx, ref); err != nil {
			return s.list, endGitHub(err)
		}
		if s.more {
			if err := s.identity(ctx, ref); err != nil {
				return s.list, endGitHub(err)
			}
		}
	}
	for i := range repos {
		report("reading "+repos[i].FullName, 2+97*i/len(repos))
		if repos[i].Archived || repos[i].Disabled {
			continue
		}
		if err := s.repository(ctx, &repos[i]); err != nil {
			return s.list, endGitHub(err)
		}
	}
	places := func(in map[string]int) string {
		var what []string
		for k, n := range in {
			what = append(what, fmt.Sprintf("%s (%d)", k, n))
		}
		sort.Strings(what)
		return strings.Join(what, ", ")
	}
	if len(s.unseen) > 0 && !s.more { // an older openlog would take what was not looked at for fixed
		return s.list, incomplete("the token may not read: %s", places(s.unseen))
	}
	j.notJudged = s.hint(ref)
	if len(s.cut) > 0 {
		return s.list, incomplete("the list is too long: %s", places(s.cut))
	}
	return s.list, nil
}

// endGitHub keeps what was found before the limit was reached.
func endGitHub(err error) error {
	if errors.Is(err, errRateLimit) {
		return incomplete("%v", err)
	}
	return err
}

// account checks an organization and lists the repositories of an organization or a person.
func (s *githubScan) account(ctx context.Context, name string) ([]githubRepo, error) {
	var org struct {
		TwoFactor   *bool  `json:"two_factor_requirement_enabled"`
		BasePermit  string `json:"default_repository_permission"`
		PublicRepos int    `json:"public_repos"`
	}
	owner := url.PathEscape(name)
	err := s.get(ctx, "/orgs/"+owner, &org)
	if githubStatus(err) == http.StatusNotFound {
		repos, err := all[githubRepo](ctx, s, "/users/"+owner+"/repos?type=owner&sort=full_name", maxRepositories)
		if githubStatus(err) != 0 {
			return nil, fmt.Errorf("cannot read the account: %w", err)
		}
		s.repositories(repos, err == nil)
		return slices.DeleteFunc(repos, func(r githubRepo) bool { return r.Fork }), s.fatal("repositories", err)
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read the account: %w", err)
	}
	s.org = true
	switch {
	case org.TwoFactor == nil:
		s.fatal("two-factor requirement", &githubError{status: http.StatusForbidden}) //nolint:errcheck // records it
	case !*org.TwoFactor:
		s.add("org-two-factor", security.SeverityHigh, "Two-factor authentication is not required in the organization", name,
			"Require two-factor authentication in the organization's security settings.", "two_factor_requirement_enabled is false", nil)
	}
	if org.BasePermit == "write" || org.BasePermit == "admin" {
		s.add("org-base-permission", security.SeverityMedium, "Every member can write to every repository", name,
			"Set the base permission to read or none and give write access per team.", "default_repository_permission is "+org.BasePermit, nil)
	}
	if err := s.workflowPermissions(ctx, "/orgs/"+owner, name); err != nil {
		return nil, err
	}
	if err := s.webhooks(ctx, "/orgs/"+owner, name); err != nil {
		return nil, err
	}
	repos, err := all[githubRepo](ctx, s, "/orgs/"+owner+"/repos?type=all&sort=full_name", maxRepositories)
	s.repositories(repos, err == nil)
	return slices.DeleteFunc(repos, func(r githubRepo) bool { return r.Fork }), s.fatal("repositories", err)
}

func (s *githubScan) repository(ctx context.Context, r *githubRepo) error {
	path, item := "/repos/"+r.FullName, strings.ToLower(r.FullName)
	reviewed := false
	if r.Size > 0 && r.DefaultBranch != "" {
		var err error
		if reviewed, err = s.branch(ctx, path, item, r.DefaultBranch); err != nil {
			return err
		}
		if err := s.workflows(ctx, path, item, r.DefaultBranch, reviewed); err != nil {
			return err
		}
	}
	for _, check := range []func() error{
		func() error { return s.workflowPermissions(ctx, path, item) },
		func() error { return s.allowedActions(ctx, path, item) },
		func() error { return s.deployKeys(ctx, path, item) },
		func() error { return s.webhooks(ctx, path, item) },
		func() error { return s.collaborators(ctx, path, item, r) },
		func() error { return s.releases(ctx, path, item) },
	} {
		if err := check(); err != nil {
			return err
		}
	}
	if !s.more {
		return nil
	}
	if err := s.clones(ctx, path, item, r); err != nil {
		return err
	}
	return s.alerts(ctx, path, item)
}

type enabled struct {
	Enabled bool `json:"enabled"`
}

// branch checks the protection of the default branch: the older branch protection and the newer rulesets together. It returns whether
// changes need a pull request.
func (s *githubScan) branch(ctx context.Context, path, item, branch string) (reviewed bool, err error) {
	var old struct {
		Reviews *struct {
			Count int `json:"required_approving_review_count"`
		} `json:"required_pull_request_reviews"`
		ForcePushes enabled `json:"allow_force_pushes"`
		Deletions   enabled `json:"allow_deletions"`
	}
	b := url.PathEscape(branch)
	err = s.get(ctx, path+"/branches/"+b+"/protection", &old)
	hasOld := err == nil
	var ge *githubError
	if errors.As(err, &ge) {
		// "Branch not protected", or a plan in which a private repository cannot protect one. Any other refusal hides the answer.
		if !strings.Contains(ge.message, "not protected") && !strings.Contains(ge.message, "Upgrade to GitHub") {
			return true, s.fatal("branch protection", err)
		}
	} else if err != nil {
		return false, err
	}
	var rules []struct {
		Type       string `json:"type"`
		Parameters struct {
			Count int `json:"required_approving_review_count"`
		} `json:"parameters"`
	}
	rerr := s.get(ctx, path+"/rules/branches/"+b, &rules)
	if githubStatus(rerr) == http.StatusForbidden && !hasOld && strings.Contains(rerr.Error(), "Upgrade to GitHub") {
		rerr = nil
	}
	if err := s.fatal("rulesets", rerr); err != nil {
		return false, err
	}
	pullRequest, noForce, approvals := hasOld && old.Reviews != nil, hasOld && !old.ForcePushes.Enabled, 0
	if old.Reviews != nil {
		approvals = old.Reviews.Count
	}
	for _, r := range rules {
		switch r.Type {
		case "pull_request":
			pullRequest, approvals = true, max(approvals, r.Parameters.Count)
		case "non_fast_forward":
			noForce = true
		}
	}
	where := item + " " + branch
	switch {
	case !hasOld && len(rules) == 0:
		s.add("branch-unprotected", security.SeverityHigh, "The default branch is not protected: "+item, where,
			"Protect the branch: require a pull request, and forbid force pushes and deletion.", "no branch protection and no ruleset for "+branch, nil)
		return false, nil
	case !pullRequest:
		s.add("branch-no-review", security.SeverityMedium, "The default branch takes changes without a pull request: "+item, where,
			"Require a pull request with at least one approval before merging.", "no pull request is required for "+branch, nil)
	case approvals == 0:
		s.add("branch-no-approval", security.SeverityLow, "Pull requests can be merged without approval: "+item, where,
			"Require at least one approval.", "required approvals: 0", nil)
	}
	if !noForce {
		s.add("branch-force-push", security.SeverityMedium, "The history of the default branch can be overwritten: "+item, where, "Forbid force pushes.", "force pushes to "+branch+" are allowed", nil)
	}
	return pullRequest, nil
}

func (s *githubScan) workflowPermissions(ctx context.Context, path, item string) error {
	var p struct {
		Default string `json:"default_workflow_permissions"`
		Approve bool   `json:"can_approve_pull_request_reviews"`
	}
	if err := s.get(ctx, path+"/actions/permissions/workflow", &p); err != nil {
		return s.fatal("workflow permissions", err)
	}
	if p.Default == "write" {
		s.add("workflow-token-writes", security.SeverityMedium, "Workflows get a token that can write: "+item, item,
			"Set the default workflow permission to read, and give single workflows what they need with permissions:.", "default_workflow_permissions is write", nil)
	}
	if p.Approve {
		s.add("workflow-approves", security.SeverityMedium, "Workflows can approve pull requests: "+item, item,
			"Turn off \"Allow GitHub Actions to create and approve pull requests\".", "can_approve_pull_request_reviews is true", nil)
	}
	return nil
}

func (s *githubScan) allowedActions(ctx context.Context, path, item string) error {
	var p struct {
		Enabled bool   `json:"enabled"`
		Allowed string `json:"allowed_actions"`
		Pinned  bool   `json:"sha_pinning_required"`
	}
	if err := s.get(ctx, path+"/actions/permissions", &p); err != nil {
		return s.fatal("allowed actions", err)
	}
	if p.Enabled && p.Allowed == "all" && !p.Pinned {
		s.add("actions-unrestricted", security.SeverityLow, "Workflows can use any action in any version: "+item, item,
			"Allow chosen actions only, or require actions to be pinned to a commit.", "allowed_actions is all, and pinning is not required", nil)
	}
	return nil
}

func (s *githubScan) deployKeys(ctx context.Context, path, item string) error {
	keys, err := all[struct {
		ID       int64  `json:"id"`
		Title    string `json:"title"`
		ReadOnly bool   `json:"read_only"`
		LastUsed string `json:"last_used"`
	}](ctx, s, path+"/keys", 500)
	facts := s.record(security.FactDeployKey, item, err)
	for _, k := range keys {
		facts.add(strconv.FormatInt(k.ID, 10), k.Title, map[bool]string{true: "read", false: "write"}[k.ReadOnly], nil)
		if !k.ReadOnly {
			s.add("deploy-key-writes", security.SeverityMedium, "A deploy key can write: "+item, fmt.Sprintf("%s key %d", item, k.ID),
				"Replace it with a read-only key, or remove it when nothing uses it.", "deploy key \""+k.Title+"\" has write access", map[string]string{"last_used": k.LastUsed})
		}
	}
	return s.fatal("deploy keys", err)
}

func (s *githubScan) webhooks(ctx context.Context, path, item string) error {
	hooks, err := all[struct {
		ID     int64 `json:"id"`
		Active bool  `json:"active"`
		Config struct {
			URL      string `json:"url"`
			Insecure any    `json:"insecure_ssl"`
			Secret   string `json:"secret"`
		} `json:"config"`
	}](ctx, s, path+"/hooks", 500)
	facts := s.record(security.FactWebhook, item, err)
	for _, h := range hooks {
		if u, perr := url.Parse(h.Config.URL); perr == nil { // the address can be a secret: its host is enough
			facts.add(strconv.FormatInt(h.ID, 10), u.Host, u.Host, nil)
		}
		if !h.Active {
			continue
		}
		u, perr := url.Parse(h.Config.URL)
		if perr != nil {
			continue
		}
		// Addresses of chat services are secrets in themselves: the host is enough.
		where, id := "webhook "+strconv.FormatInt(h.ID, 10)+" to "+u.Host, fmt.Sprintf("%s webhook %d", item, h.ID)
		if u.Scheme != "https" || fmt.Sprint(h.Config.Insecure) == "1" {
			s.add("webhook-insecure", security.SeverityHigh, "A webhook sends events without a checked TLS connection: "+item, id, "Use an https address and turn on SSL verification.", where, nil)
		}
		if h.Config.Secret == "" {
			s.add("webhook-no-secret", security.SeverityLow, "A webhook has no secret: "+item, id,
				"Set a secret and have the receiver check the signature, or anybody can send it events.", where, nil)
		}
	}
	return s.fatal("webhooks", err)
}

func (s *githubScan) collaborators(ctx context.Context, path, item string, r *githubRepo) error {
	kind := "outside"
	if r.Owner.Type == "User" { // a person's repository has no members, only people who were invited
		kind = "direct"
	}
	people, err := all[struct {
		Login       string `json:"login"`
		Permissions struct {
			Admin    bool `json:"admin"`
			Maintain bool `json:"maintain"`
			Push     bool `json:"push"`
		} `json:"permissions"`
	}](ctx, s, path+"/collaborators?affiliation="+kind, 1000)
	facts := s.record(security.FactCollaborator, item, err)
	for _, p := range people {
		if !strings.EqualFold(p.Login, r.Owner.Login) {
			may := "read"
			switch {
			case p.Permissions.Admin:
				may = "admin"
			case p.Permissions.Maintain:
				may = "maintain"
			case p.Permissions.Push:
				may = "write"
			}
			facts.add(strings.ToLower(p.Login), p.Login, may, nil)
		}
		if strings.EqualFold(p.Login, r.Owner.Login) || !(p.Permissions.Push || p.Permissions.Maintain || p.Permissions.Admin) {
			continue
		}
		severity, can := security.SeverityMedium, "write"
		if p.Permissions.Admin {
			severity, can = security.SeverityHigh, "administer"
		}
		s.add("outside-collaborator", severity, "Somebody from outside can "+can+": "+p.Login+" on "+item, item+" "+strings.ToLower(p.Login),
			"Check whether they still need it, and take the access away if not.", p.Login+" can "+can, nil)
	}
	return s.fatal("collaborators", err)
}

// workflows reports workflow files whose current version did not come through a merged pull request.
func (s *githubScan) workflows(ctx context.Context, path, item, branch string, reviewed bool) error {
	var files []struct {
		Path string `json:"path"`
		Type string `json:"type"`
		SHA  string `json:"sha"`
	}
	err := s.get(ctx, path+"/contents/.github/workflows?ref="+url.QueryEscape(branch), &files)
	if githubStatus(err) == http.StatusNotFound {
		s.record(security.FactWorkflow, item, nil)
		return nil // the repository could be read, so there are none
	}
	if err != nil {
		return s.fatal("workflow files", err)
	}
	facts := s.record(security.FactWorkflow, item, nil)
	why := make([]map[string]string, len(files)) // what is known about the last change of each
	for i := range files {
		if why[i] = map[string]string{}; isWorkflow(files[i].Type, files[i].Path) {
			facts.add(files[i].Path, files[i].Path, files[i].SHA, why[i])
		}
	}
	var known map[string]bool // who has committed here before; nil = not asked yet
	for i, f := range files {
		if i == maxWorkflows {
			return s.fatal("workflow files", incomplete("more than %d", maxWorkflows))
		}
		if !isWorkflow(f.Type, f.Path) {
			continue
		}
		var commits []struct {
			SHA    string `json:"sha"`
			Author *struct {
				Login string `json:"login"`
				Type  string `json:"type"`
			} `json:"author"`
			Commit struct {
				Committer struct {
					Date string `json:"date"`
				} `json:"committer"`
				Verification struct {
					Verified bool `json:"verified"`
				} `json:"verification"`
			} `json:"commit"`
		}
		if err := s.get(ctx, path+"/commits?per_page=1&sha="+url.QueryEscape(branch)+"&path="+url.QueryEscape(f.Path), &commits); err != nil {
			return s.fatal("workflow history", err)
		}
		if len(commits) == 0 || len(commits[0].SHA) < 12 {
			continue
		}
		c := commits[0]
		var pulls []struct {
			MergedAt *string `json:"merged_at"`
		}
		if err := s.get(ctx, path+"/commits/"+url.PathEscape(c.SHA)+"/pulls", &pulls); err != nil {
			return s.fatal("pull requests", err)
		}
		if slices.ContainsFunc(pulls, func(p struct {
			MergedAt *string `json:"merged_at"`
		}) bool {
			return p.MergedAt != nil
		}) {
			why[i][security.FactReviewed] = "true"
			continue
		}
		if known == nil {
			if known, err = s.contributors(ctx, path); err != nil {
				return err
			}
		}
		who, stranger := "somebody without a GitHub account", true
		if c.Author != nil {
			who, stranger = c.Author.Login, c.Author.Type == "Bot" || !known[strings.ToLower(c.Author.Login)]
		}
		why[i][security.FactStranger], why[i]["commit"], why[i]["author"] = strconv.FormatBool(stranger), c.SHA[:12], who
		severity, title := security.SeverityLow, "A workflow was changed without a pull request: "
		if reviewed {
			severity, title = security.SeverityHigh, "A workflow was changed past the required pull request: "
		}
		// The commit is part of it: the next change like this is another event to look at.
		s.add("workflow-unreviewed", severity, title+item+" "+f.Path, item+" "+f.Path+"@"+c.SHA[:12],
			"Look at the change. A workflow runs with the repository's secrets, so changes to it should be reviewed.", fmt.Sprintf("commit %s by %s on %s", c.SHA[:12], who, c.Commit.Committer.Date),
			map[string]string{"signature_verified": strconv.FormatBool(c.Commit.Verification.Verified)})
	}
	return nil
}

// signature are endings of files that prove where a release comes from.
var signature = []string{".sig", ".asc", ".gpg", ".minisig", ".sigstore", ".sigstore.json", ".bundle", ".intoto.jsonl", ".p7s"}

func (s *githubScan) releases(ctx context.Context, path, item string) error {
	var r struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	err := s.get(ctx, path+"/releases/latest", &r)
	if githubStatus(err) == http.StatusNotFound {
		return nil
	}
	if err != nil {
		return s.fatal("releases", err)
	}
	digest := ""
	for _, a := range r.Assets {
		name := strings.ToLower(a.Name)
		if slices.ContainsFunc(signature, func(x string) bool { return strings.HasSuffix(name, x) }) {
			return nil
		}
		if digest == "" {
			digest = a.Digest
		}
	}
	if len(r.Assets) == 0 {
		return nil // only the source, which the tag identifies
	}
	if digest != "" {
		var at struct {
			Attestations []json.RawMessage `json:"attestations"`
		}
		err := s.get(ctx, path+"/attestations/"+url.PathEscape(digest), &at)
		if err == nil && len(at.Attestations) > 0 {
			return nil
		}
		if err != nil && githubStatus(err) != http.StatusNotFound {
			return s.fatal("attestations", err)
		}
	}
	s.add("release-unsigned", security.SeverityLow, "The files of the latest release are not signed: "+item, item,
		"Sign them, or let the workflow that builds them create an attestation, so that users can tell them from replaced ones.",
		fmt.Sprintf("release %s has %d files, no signature and no attestation", r.Tag, len(r.Assets)), nil)
	return nil
}
