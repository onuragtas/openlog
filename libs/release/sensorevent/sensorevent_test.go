package sensorevent

import "testing"

func TestTool(t *testing.T) {
	for program, want := range map[string]string{
		"/usr/bin/bash": ToolShell, "/bin/busybox": ToolShell, "/usr/bin/python3.11": ToolInterpreter, "/usr/bin/php8.2": ToolInterpreter,
		"/usr/bin/nc.traditional": ToolDownload, "/usr/bin/curl": ToolDownload, "/usr/bin/bash-static": ToolShell, "/usr/bin/php-fpm8.2": ToolInterpreter,
		"/usr/sbin/nginx": "", "/usr/bin/shasum": "", "/usr/sbin/sshd": "", "/opt/app/server": "", "": "",
	} {
		if got := Tool(program); got != want {
			t.Errorf("Tool(%q) = %q, want %q", program, got, want)
		}
	}
}
