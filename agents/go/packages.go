package openlog

import (
	"context"
	"encoding/json"
	"net/netip"
	"runtime"
	"runtime/debug"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/log"
)

// packagesEvent is the log record that carries the modules of this binary (docs/contracts/apm.md §14): openlog compares them with the
// known vulnerabilities. Every module in the list is compiled in, so all of them count as loaded.
const packagesEvent = "app.packages"

// maxPackages is far above what a binary is built from; openlog takes 5000.
const maxPackages = 4000

// reportPackages emits the modules the binary was built from. The Go toolchain writes them into the binary, so this reads memory and no
// file; a binary that was built without modules, or stripped of its build information, sends nothing.
func reportPackages(ctx context.Context, lp log.LoggerProvider) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	list, truncated := buildPackages(info, runtime.Version())
	if len(list) == 0 {
		return
	}
	body, err := json.Marshal(list)
	if err != nil {
		return
	}
	var r log.Record
	r.SetEventName(packagesEvent)
	r.SetSeverity(log.SeverityInfo)
	r.SetBody(attribute.StringValue(string(body)))
	r.AddAttributes(attribute.String("app.packages.ecosystem", "Go"))
	if truncated {
		r.AddAttributes(attribute.Bool("app.packages.truncated", true))
	}
	lp.Logger("openlog", log.WithInstrumentationVersion(Version)).Emit(ctx, r)
}

// publicHosts serve modules of many owners, so sharing one with the application's own module says nothing.
var publicHosts = map[string]bool{"github.com": true, "gitlab.com": true, "bitbucket.org": true, "codeberg.org": true, "gitee.com": true, "gopkg.in": true,
	"golang.org": true, "google.golang.org": true, "git.sr.ht": true}

// privateModule reports whether a module comes from a server of the organization's own. Unlike a package name of other languages, a
// module path begins with the name of the server it is fetched from, and that name stays here. No advisory is published about such a
// module anyway.
func privateModule(path, mainPath string) bool {
	host, _, _ := strings.Cut(path, "/")
	name, _, port := strings.Cut(host, ":")
	if _, err := netip.ParseAddr(name); err == nil || port {
		return true
	}
	own, _, _ := strings.Cut(mainPath, "/")
	if host == own && strings.Contains(host, ".") && !publicHosts[host] {
		return true
	}
	dot := strings.LastIndexByte(name, '.')
	if dot < 0 {
		return true // the go command only fetches from a host with a dot; anything else was vendored or replaced by hand
	}
	switch name[dot+1:] {
	case "local", "localdomain", "internal", "intranet", "corp", "lan", "home", "private", "test":
		return true
	}
	return false
}

// buildPackages lists the dependencies as [path, version, 1]. The application's own module is left out: nobody publishes advisories
// about it, and its path is nobody's business. So are the modules of its own server (privateModule). The standard library is a module to
// OSV, with the version of the toolchain.
func buildPackages(info *debug.BuildInfo, goVersion string) (list [][3]any, truncated bool) {
	if v, ok := strings.CutPrefix(goVersion, "go"); ok { // not "devel go1.27-abc"
		v, _, _ = strings.Cut(v, " ") // "go1.26.1 X:experiment"
		list = append(list, [3]any{"stdlib", v, 1})
	}
	for _, m := range info.Deps {
		// What is compiled in is the replacement. A directory on the build machine has no version, and its path stays there.
		if m.Replace != nil {
			m = m.Replace
		}
		if m.Version == "" || m.Version == "(devel)" || privateModule(m.Path, info.Main.Path) {
			continue
		}
		if len(list) == maxPackages {
			return list, true
		}
		list = append(list, [3]any{m.Path, m.Version, 1})
	}
	return list, false
}
