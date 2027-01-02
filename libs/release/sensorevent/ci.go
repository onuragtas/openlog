package sensorevent

import (
	"slices"
	"strings"
)

// ciSystem is a CI whose agent runs as an account of its own on the host.
type ciSystem struct {
	name     string
	accounts []string
	// inside are names of directories: what runs below one of them is a build. Of Jenkins that is the workspace alone, because commands that somebody runs in its script console
	// start in its home.
	inside []string
}

var ciSystems = []ciSystem{
	{"jenkins", []string{"jenkins", "jenkins-agent", "jenkins-slave"}, []string{"workspace"}},
	{"gitlab-runner", []string{"gitlab-runner", "gitlab_runner"}, []string{"builds"}},
	{"actions-runner", []string{"actions-runner", "github-runner"}, []string{"_work", "actions-runner"}},
	{"buildkite-agent", []string{"buildkite-agent", "buildkite"}, []string{"builds", "buildkite-agent"}},
	{"teamcity", []string{"teamcity", "teamcity-agent", "buildagent"}, []string{"work", "buildagent"}},
}

// CI returns the CI an account belongs to, "" = none.
func CI(account string) string {
	if c := ciOf(account); c != nil {
		return c.name
	}
	return ""
}

func ciOf(account string) *ciSystem {
	for i := range ciSystems {
		if slices.Contains(ciSystems[i].accounts, strings.ToLower(account)) {
			return &ciSystems[i]
		}
	}
	return nil
}

// OutsideWorkspace reports whether the account of a CI started a program in a directory where it does not build. Without a directory nothing is known, and the answer is no.
func (p *Process) OutsideWorkspace() bool {
	c := ciOf(p.User)
	if c == nil || !strings.HasPrefix(p.Directory, "/") {
		return false
	}
	for part := range strings.SplitSeq(p.Directory, "/") {
		part, _, _ = strings.Cut(strings.ToLower(part), "@") // Jenkins: workspace@tmp, workspace@2
		if slices.Contains(c.inside, part) {
			return false
		}
	}
	return true
}
