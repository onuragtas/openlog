package scanner

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/security"
)

// What GitHub says about an account besides its settings (docs/contracts/scanner.md §4.3, D-187): lists that openlog compares with those of the scan
// before, such as keys and collaborators; the second factor of accounts; and GitHub's own alerts. Everything is read with GET.

// githubNeed is what has to be allowed to read something, and the rules that say nothing without it.
type githubNeed struct {
	permission string // of a fine-grained token
	rules      []string
}

// Names of what is read, as the hint shows them.
const (
	readTwoFactor  = "two-factor authentication of the account"
	readDependabot = "Dependabot alerts"
	readCode       = "code scanning alerts"
	readSecrets    = "secret scanning alerts"
)

const (
	repoAdministration = "Repository permissions > Administration: read-only"
	repoContents       = "Repository permissions > Contents: read-only"
	orgAdministration  = "Organization permissions > Administration: read-only, by an owner"
)

// githubNeeds follows https://docs.github.com/en/rest/authentication/permissions-required-for-fine-grained-personal-access-tokens.
var githubNeeds = map[string]githubNeed{
	"branch protection":      {repoAdministration, []string{"branch-unprotected", "branch-no-review", "branch-no-approval", "branch-force-push"}},
	"rulesets":               {"Repository permissions > Metadata: read-only", []string{"branch-unprotected", "branch-no-review", "branch-no-approval", "branch-force-push"}},
	"workflow permissions":   {repoAdministration, []string{"workflow-token-writes", "workflow-approves"}},
	"allowed actions":        {repoAdministration, []string{"actions-unrestricted"}},
	"deploy keys":            {repoAdministration, []string{"deploy-key-writes"}},
	"clones":                 {repoAdministration, nil},
	"webhooks":               {"Repository permissions > Webhooks: read-only (and of an organization: Organization permissions > Webhooks: read-only)", []string{"webhook-insecure", "webhook-no-secret"}},
	"collaborators":          {"Repository permissions > Metadata: read-only, by somebody who may write to the repository", []string{"outside-collaborator"}},
	"repositories":           {"Repository access > All repositories", nil},
	"workflow files":         {repoContents, []string{"workflow-unreviewed"}},
	"workflow history":       {repoContents, []string{"workflow-unreviewed"}},
	"pull requests":          {"Repository permissions > Pull requests: read-only", []string{"workflow-unreviewed"}},
	"releases":               {repoContents, []string{"release-unsigned"}},
	"attestations":           {"Repository permissions > Attestations: read-only", []string{"release-unsigned"}},
	readDependabot:           {"Repository permissions > Dependabot alerts: read-only", []string{"dependabot-alert"}},
	readCode:                 {"Repository permissions > Code scanning alerts: read-only", []string{"code-scanning-alert"}},
	readSecrets:              {"Repository permissions > Secret scanning alerts: read-only", []string{"secret-alert"}},
	"e-mail addresses":       {"Account permissions > Email addresses: read-only", nil},
	"two-factor requirement": {orgAdministration, []string{"org-two-factor"}},
	"members without two-factor authentication": {"Organization permissions > Members: read-only, by an owner", []string{"member-two-factor"}},
	"members": {"Organization permissions > Members: read-only", nil},
	"apps":    {orgAdministration, nil},
	// Not a permission of a fine-grained token at all.
	readTwoFactor: {"a classic token with no scope but read:user; GitHub does not show it to a fine-grained one", []string{"account-two-factor"}},
}

// hint makes one finding of everything the token may not read, and returns the rules that were not judged because of it.
func (s *githubScan) hint(target string) []string {
	if len(s.unseen) == 0 {
		return nil
	}
	missing, notJudged := map[string][]string{}, []string{}
	for what := range s.unseen {
		n := githubNeeds[what]
		p := firstNonEmpty(n.permission, "a permission to read "+what)
		missing[p] = append(missing[p], what)
		for _, r := range n.rules {
			if r = "github." + r; !slices.Contains(notJudged, r) {
				notJudged = append(notJudged, r)
			}
		}
	}
	permissions := make([]string, 0, len(missing))
	for p := range missing {
		sort.Strings(missing[p])
		permissions = append(permissions, p)
	}
	sort.Strings(permissions)
	var lines []string
	for _, p := range permissions {
		lines = append(lines, p+", to read: "+strings.Join(missing[p], ", "))
	}
	severity := security.SeverityLow
	if _, ok := s.unseen[readTwoFactor]; ok && len(s.unseen) == 1 {
		severity = security.SeverityInfo // nothing is wrong with the token; GitHub has no permission for it
	}
	f := security.ResultsFinding{RuleID: "github.token-permissions", Severity: severity, Title: "The GitHub token may not read everything that is checked: " + target, Item: "token",
		Description: "These checks say nothing until the token may read what they need. Findings they made before stay as they are. Without read-only permissions:\n" + strings.Join(lines, "\n"),
		Remediation: "On GitHub, open Settings > Developer settings > Fine-grained tokens, edit the token and add the read-only permissions above. It never needs one that writes. If you do not want a check, accept this finding."}
	for i, l := range lines {
		if i == security.MaxEvidence {
			break
		}
		f.Evidence = append(f.Evidence, security.ResultsEvidence{Text: l})
	}
	s.list = append(s.list, f)
	sort.Strings(notJudged)
	return notJudged
}

var linkNext = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)

// nextPage is the path of the next page; "" when there is none or it is on another server, which would get the token.
func nextPage(link, base string) string {
	m := linkNext.FindStringSubmatch(link)
	if m == nil {
		return ""
	}
	path, ok := strings.CutPrefix(m[1], base)
	if !ok || !strings.HasPrefix(path, "/") {
		return ""
	}
	return path
}

// pages reads a list that is paged by its Link header only.
func pages[T any](ctx context.Context, s *githubScan, path string, most int) ([]T, error) {
	var out []T
	for first := path; path != ""; path = s.next {
		var part []T
		if err := s.get(ctx, path, &part); err != nil {
			return out, err
		}
		if out = append(out, part...); len(out) >= most && s.next != "" {
			what, _, _ := strings.Cut(first, "?")
			return out[:most], incomplete("only the first %d entries of %s were read", most, what)
		}
	}
	return out, nil
}

// factList is a list for openlog to compare. It writes into the scan, so that what was read before an error is kept.
type factList struct {
	s  *githubScan
	at int // -1 = nothing is recorded, because nothing could be read
}

// record begins a list; err is how reading it ended. One that could not be read is not sent at all, so nothing is concluded from it.
func (s *githubScan) record(kind, group string, err error) factList {
	if githubStatus(err) != 0 || err != nil && !isIncomplete(err) {
		return factList{s, -1}
	}
	s.facts = append(s.facts, security.ScanFacts{Kind: kind, Group: group, Complete: err == nil, Facts: []security.ScanFact{}})
	return factList{s, len(s.facts) - 1}
}

func isIncomplete(err error) bool { _, ok := err.(*Incomplete); return ok } //nolint:errorlint // made in this package, never wrapped

func (l factList) add(key, name, value string, attrs map[string]string) {
	if l.at >= 0 {
		f := &l.s.facts[l.at]
		f.Facts = append(f.Facts, security.ScanFact{Key: key, Name: name, Value: value, Attributes: attrs})
	}
}

func isWorkflow(kind, path string) bool {
	return kind == "file" && (strings.HasSuffix(path, ".yml") || strings.HasSuffix(path, ".yaml"))
}

// repositories records which there are and who may see them.
func (s *githubScan) repositories(repos []githubRepo, complete bool) {
	var err error
	if !complete {
		err = incomplete("cut")
	}
	l := s.record(security.FactRepository, "", err)
	for _, r := range repos {
		if r.ID == 0 || r.Fork { // a fork shows what is public already
			continue
		}
		visibility := security.RepositoryPublic
		if r.Private {
			visibility = security.RepositoryPrivate
		}
		l.add(strconv.FormatInt(r.ID, 10), strings.ToLower(r.FullName), visibility, nil)
	}
}

// identity looks at the account itself: what gives access to it, and its second factor.
func (s *githubScan) identity(ctx context.Context, name string) error {
	if s.org {
		return s.members(ctx, name)
	}
	user := "/users/" + url.PathEscape(name)
	type key struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
		Name  string `json:"name"`
		KeyID string `json:"key_id"`
	}
	// Everybody may read these, so they need no permission.
	access, err := all[key](ctx, s, user+"/keys", 500)
	if githubStatus(err) == 0 && err != nil && !isIncomplete(err) {
		return err
	}
	l := s.record(security.FactAccessKey, "", err)
	for _, k := range access {
		l.add(strconv.FormatInt(k.ID, 10), fmt.Sprintf("%s key %d", name, k.ID), "", nil)
	}
	ssh, err := all[key](ctx, s, user+"/ssh_signing_keys", 500)
	if githubStatus(err) == 0 && err != nil && !isIncomplete(err) {
		return err
	}
	gpg, gerr := all[key](ctx, s, user+"/gpg_keys", 500)
	if githubStatus(gerr) == 0 && gerr != nil && !isIncomplete(gerr) {
		return gerr
	}
	if err == nil {
		err = gerr
	}
	l = s.record(security.FactSigningKey, "", err)
	for _, k := range ssh {
		l.add("ssh:"+strconv.FormatInt(k.ID, 10), firstNonEmpty(k.Title, "SSH key "+strconv.FormatInt(k.ID, 10)), "", nil)
	}
	for _, k := range gpg {
		l.add("gpg:"+strconv.FormatInt(k.ID, 10), strings.TrimSpace("GPG key "+k.KeyID+" "+k.Name), "", nil)
	}

	var me struct {
		Login     string `json:"login"`
		TwoFactor *bool  `json:"two_factor_authentication"`
	}
	if err := s.get(ctx, "/user", &me); githubStatus(err) != 0 || err == nil && !strings.EqualFold(me.Login, name) {
		return nil // the token is somebody else's, and nobody else can see the rest
	} else if err != nil {
		return err
	}
	switch {
	case me.TwoFactor == nil:
		s.fatal(readTwoFactor, &githubError{status: http.StatusForbidden}) //nolint:errcheck // records it
	case !*me.TwoFactor:
		s.add("account-two-factor", security.SeverityCritical, "The GitHub account has no second factor: "+name, name,
			"Turn on two-factor authentication in the account's settings, with a passkey or an authenticator app. Whoever learns the password has every repository until then.", "two_factor_authentication is false", nil)
	}
	emails, err := all[struct {
		Email   string `json:"email"`
		Primary bool   `json:"primary"`
	}](ctx, s, "/user/emails", 500)
	l = s.record(security.FactEmail, "", err)
	for _, e := range emails {
		l.add(strings.ToLower(e.Email), e.Email, "", nil)
	}
	return s.fatal("e-mail addresses", err)
}

// members looks at who belongs to an organization and which apps act in it.
func (s *githubScan) members(ctx context.Context, name string) error {
	type member struct {
		Login string `json:"login"`
	}
	org := "/orgs/" + url.PathEscape(name)
	list, err := all[member](ctx, s, org+"/members", 5000)
	l := s.record(security.FactMember, "", err)
	for _, m := range list {
		l.add(strings.ToLower(m.Login), m.Login, "", nil)
	}
	if err := s.fatal("members", err); err != nil {
		return err
	}
	const readWithout = "members without two-factor authentication"
	without, err := all[member](ctx, s, org+"/members?filter=2fa_disabled", 1000)
	if githubStatus(err) == http.StatusUnprocessableEntity { // "Only owners can use this filter."
		err = &githubError{status: http.StatusForbidden}
	}
	if err := s.fatal(readWithout, err); err != nil {
		return err
	}
	for _, m := range without {
		s.add("member-two-factor", security.SeverityHigh, "A member has no second factor: "+m.Login+" in "+name, strings.ToLower(m.Login),
			"Ask them to turn on two-factor authentication, then require it for the organization.", m.Login+" is listed by filter=2fa_disabled", nil)
	}
	var apps []security.ScanFact
	for page := 1; page <= 10; page++ {
		var in struct {
			Installations []struct {
				ID     int64  `json:"id"`
				Slug   string `json:"app_slug"`
				Choice string `json:"repository_selection"`
			} `json:"installations"`
		}
		if err := s.get(ctx, org+"/installations?per_page=100&page="+strconv.Itoa(page), &in); err != nil {
			return s.fatal("apps", err)
		}
		for _, a := range in.Installations {
			apps = append(apps, security.ScanFact{Key: strconv.FormatInt(a.ID, 10), Name: a.Slug, Attributes: map[string]string{"repositories": a.Choice}})
		}
		if len(in.Installations) < 100 {
			break
		}
	}
	l = s.record(security.FactApp, "", nil)
	for _, a := range apps {
		l.add(a.Key, a.Name, "", a.Attributes)
	}
	return nil
}

// contributors are the accounts that had committed to a repository before the change in question: one commit is that change.
func (s *githubScan) contributors(ctx context.Context, path string) (map[string]bool, error) {
	out := map[string]bool{}
	list, err := all[struct {
		Login   string `json:"login"`
		Commits int    `json:"contributions"`
	}](ctx, s, path+"/contributors", 500)
	if err != nil && !isIncomplete(err) && githubStatus(err) == 0 {
		return out, err
	}
	for _, c := range list {
		out[strings.ToLower(c.Login)] = c.Commits > 1
	}
	return out, nil
}

// A day counts as a spike when more different cloners came than on any day before, and at least minCloners; or when there were far more clones than ever.
// The days before have to be minCloneDays, or a repository that somebody starts to use would be one.
const (
	minCloners    = 3
	minCloneDays  = 3
	moreClones    = 20
	timesAsMany   = 3
	recentCloning = 24 * time.Hour // the days that are judged; GitHub still counts them
)

// clones looks for a day on which a private repository was cloned as never before in the two weeks that GitHub remembers. A machine that clones it with
// every build does so every day, and is what a day is compared with.
func (s *githubScan) clones(ctx context.Context, path, item string, r *githubRepo) error {
	if !r.Private || r.Size == 0 {
		return nil
	}
	var in struct {
		Clones []struct {
			At      time.Time `json:"timestamp"`
			Count   int       `json:"count"`
			Uniques int       `json:"uniques"`
		} `json:"clones"`
	}
	if err := s.get(ctx, path+"/traffic/clones?per=day", &in); err != nil {
		return s.fatal("clones", err)
	}
	// Never complete: a day that GitHub has forgotten is not one that is gone.
	l := s.record(security.FactCloneSpike, item, incomplete("two weeks"))
	recent := s.g.clock().UTC().Add(-recentCloning).Truncate(24 * time.Hour)
	days, clones, cloners := 0, 0, 0
	for _, d := range in.Clones {
		if d.At.Before(recent) {
			days, clones, cloners = days+1, max(clones, d.Count), max(cloners, d.Uniques)
		}
	}
	if days < minCloneDays {
		return nil
	}
	for _, d := range in.Clones {
		if d.At.Before(recent) || !(d.Uniques >= minCloners && d.Uniques > cloners || d.Count >= clones+moreClones && d.Count > timesAsMany*clones) {
			continue
		}
		l.add(d.At.UTC().Format(time.DateOnly), item, fmt.Sprintf("%d clones by %d on %s, at most %d by %d on a day before", d.Count, d.Uniques, d.At.UTC().Format(time.DateOnly), clones, cloners), nil)
	}
	return nil
}

// off reports whether GitHub says that a repository does not use a feature, as opposed to that the token may not see it.
func off(err error) bool {
	m := ""
	if ge, ok := err.(*githubError); ok { //nolint:errorlint // made by get and returned as it is
		m = strings.ToLower(ge.message)
	}
	return strings.Contains(m, "disabled") || strings.Contains(m, "not enabled") || strings.Contains(m, "must be enabled") || strings.Contains(m, "no analysis found") ||
		strings.Contains(m, "not available for")
}

// maxAlerts bounds the alerts of one kind that are read of a repository.
const maxAlerts = 1000

// alerts reads what GitHub itself found in a repository. What the repository does not use is no gap of the token.
func (s *githubScan) alerts(ctx context.Context, path, item string) error {
	done := func(what string, err error) error {
		if off(err) {
			return nil
		}
		return s.fatal(what, err)
	}
	if err := done(readDependabot, s.dependabot(ctx, path, item)); err != nil {
		return err
	}
	if err := done(readCode, s.codeAlerts(ctx, path, item)); err != nil {
		return err
	}
	return done(readSecrets, s.secretAlerts(ctx, path, item))
}

// dependabot makes one finding per package: a package can have dozens of advisories, and one update closes them.
func (s *githubScan) dependabot(ctx context.Context, path, item string) error {
	list, err := pages[struct {
		Number     int    `json:"number"`
		URL        string `json:"html_url"`
		Dependency struct {
			Package struct {
				Ecosystem string `json:"ecosystem"`
				Name      string `json:"name"`
			} `json:"package"`
			Manifest string `json:"manifest_path"`
			Scope    string `json:"scope"`
		} `json:"dependency"`
		Advisory struct {
			GHSA     string `json:"ghsa_id"`
			CVE      string `json:"cve_id"`
			Summary  string `json:"summary"`
			Severity string `json:"severity"`
		} `json:"security_advisory"`
		Vulnerability struct {
			Fixed *struct {
				Version string `json:"identifier"`
			} `json:"first_patched_version"`
		} `json:"security_vulnerability"`
	}](ctx, s, path+"/dependabot/alerts?state=open&severity=critical,high&per_page=100", maxAlerts)
	at := map[string]int{}
	for _, a := range list {
		severity := a.Advisory.Severity
		if severity != security.SeverityCritical && severity != security.SeverityHigh || a.Dependency.Scope == "development" {
			continue // what never leaves a developer's machine or the CI can wait for the next update
		}
		p := a.Dependency.Package
		key := item + " " + p.Ecosystem + "/" + p.Name
		fixed := "no fixed version yet"
		if a.Vulnerability.Fixed != nil {
			fixed = "fixed in " + a.Vulnerability.Fixed.Version
		}
		ev := security.ResultsEvidence{Text: fmt.Sprintf("%s: %s, %s", firstNonEmpty(a.Advisory.CVE, a.Advisory.GHSA), a.Advisory.Summary, fixed),
			Attributes: map[string]string{"cve": a.Advisory.CVE, "advisory": a.Advisory.GHSA, "manifest": a.Dependency.Manifest}}
		i, ok := at[key]
		if !ok {
			i = len(s.list)
			at[key] = i
			s.list = append(s.list, security.ResultsFinding{RuleID: "github.dependabot-alert", Severity: severity, Title: fmt.Sprintf("Dependabot: %s has a known vulnerability in %s", p.Name, item),
				Item: key, Remediation: "Update the package and merge the pull request that Dependabot offers. The finding closes when GitHub has closed the alerts.", References: []string{a.URL}})
		}
		f := &s.list[i]
		if severity == security.SeverityCritical {
			f.Severity = severity
		}
		if len(f.Evidence) < security.MaxEvidence {
			f.Evidence = append(f.Evidence, ev)
		}
	}
	return err
}

// codeAlerts makes one finding per rule and repository.
func (s *githubScan) codeAlerts(ctx context.Context, path, item string) error {
	list, err := pages[struct {
		URL  string `json:"html_url"`
		Rule struct {
			ID          string `json:"id"`
			Description string `json:"description"`
			Level       string `json:"security_severity_level"`
		} `json:"rule"`
		Tool struct {
			Name string `json:"name"`
		} `json:"tool"`
		Instance struct {
			Location struct {
				Path string `json:"path"`
				Line int    `json:"start_line"`
			} `json:"location"`
		} `json:"most_recent_instance"`
	}](ctx, s, path+"/code-scanning/alerts?state=open&per_page=100", maxAlerts)
	at := map[string]int{}
	for _, a := range list {
		if a.Rule.Level != security.SeverityCritical && a.Rule.Level != security.SeverityHigh {
			continue
		}
		key := item + " " + a.Tool.Name + "/" + a.Rule.ID
		i, ok := at[key]
		if !ok {
			i = len(s.list)
			at[key] = i
			s.list = append(s.list, security.ResultsFinding{RuleID: "github.code-scanning-alert", Severity: a.Rule.Level, Item: key, References: []string{a.URL},
				Title:       fmt.Sprintf("%s: %s in %s", firstNonEmpty(a.Tool.Name, "Code scanning"), firstNonEmpty(a.Rule.Description, a.Rule.ID), item),
				Remediation: "Look at the alert on GitHub and correct the code, or dismiss it there with a reason. The finding closes either way."})
		}
		if f := &s.list[i]; len(f.Evidence) < security.MaxEvidence {
			f.Evidence = append(f.Evidence, security.ResultsEvidence{Text: fmt.Sprintf("%s line %d", a.Instance.Location.Path, a.Instance.Location.Line)})
		}
	}
	return err
}

// secretAlerts makes one finding per secret. GitHub is asked to leave the secret out (hide_secret), and the field is not read either, because an older
// GitHub Enterprise Server sends it all the same.
func (s *githubScan) secretAlerts(ctx context.Context, path, item string) error {
	list, err := pages[struct {
		Number   int    `json:"number"`
		URL      string `json:"html_url"`
		Created  string `json:"created_at"`
		Type     string `json:"secret_type"`
		TypeName string `json:"secret_type_display_name"`
		Validity string `json:"validity"`
		Leaked   bool   `json:"publicly_leaked"`
	}](ctx, s, path+"/secret-scanning/alerts?state=open&hide_secret=true&per_page=100", maxAlerts)
	for _, a := range list {
		severity := security.SeverityHigh
		switch {
		case a.Validity == "active" || a.Leaked:
			severity = security.SeverityCritical
		case a.Validity == "inactive":
			severity = security.SeverityMedium
		}
		name := firstNonEmpty(a.TypeName, a.Type, "secret")
		s.list = append(s.list, security.ResultsFinding{RuleID: "github.secret-alert", Severity: severity, Title: fmt.Sprintf("GitHub found a secret in %s: %s", item, name),
			Item: fmt.Sprintf("%s secret %d", item, a.Number), References: []string{a.URL},
			Remediation: "Revoke the secret where it was issued and replace it: removing it from the code does not help, because the history and every copy still have it. Then close the alert on GitHub.",
			Evidence: []security.ResultsEvidence{{Text: fmt.Sprintf("%s, found %s. openlog does not read the secret itself.", name, a.Created),
				Attributes: map[string]string{"validity": a.Validity, "publicly_leaked": strconv.FormatBool(a.Leaked)}}}})
	}
	return err
}
