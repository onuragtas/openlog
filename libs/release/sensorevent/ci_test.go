package sensorevent

import "testing"

func TestOutsideWorkspace(t *testing.T) {
	for _, tc := range []struct {
		user, dir string
		want      bool
	}{
		{"jenkins", "/var/lib/jenkins", true}, {"jenkins", "/", true}, {"jenkins", "/tmp", true}, {"jenkins", "", false},
		{"jenkins", "/var/lib/jenkins/workspace/shop", false}, {"jenkins", "/var/lib/jenkins/jobs/shop/workspace", false},
		{"jenkins", "/home/jenkins/agent/workspace/shop@2/web", false}, {"jenkins", "/var/lib/jenkins/workspace@tmp/x", false},
		{"jenkins", "/srv/workspaces/x", true},
		{"gitlab-runner", "/home/gitlab-runner/builds/ab12/0/shop/web", false}, {"gitlab-runner", "/home/gitlab-runner", true},
		{"actions-runner", "/home/actions-runner/_work/web/web", false}, {"github-runner", "/opt/actions-runner/bin", false}, {"github-runner", "/etc", true},
		{"buildkite-agent", "/var/lib/buildkite-agent/builds/a/b", false}, {"buildkite-agent", "/root", true},
		{"teamcity", "/opt/buildAgent/work/1a2b", false}, {"teamcity", "/var/tmp", true},
		{"alice", "/tmp", false}, {"", "/tmp", false},
	} {
		if got := (&Process{User: tc.user, Directory: tc.dir}).OutsideWorkspace(); got != tc.want {
			t.Errorf("%s in %q: %t", tc.user, tc.dir, got)
		}
	}
}
