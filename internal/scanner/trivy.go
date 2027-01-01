package scanner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
)

// Trivy looks for known vulnerabilities in the packages of a container image. It reads the image from its registry, without credentials
// and without Docker.
type Trivy struct {
	Path, CacheDir, WorkDir string

	once    sync.Once
	version string
	err     error
}

// Status implements Engine.
func (t *Trivy) Status(ctx context.Context) security.ScannerEngine {
	t.once.Do(func() {
		var out []byte
		out, t.err = exec.CommandContext(ctx, t.Path, "--version").Output()
		first, _, _ := strings.Cut(string(out), "\n")
		t.version = strings.TrimSpace(strings.TrimPrefix(first, "Version:"))
	})
	e := security.ScannerEngine{Name: "Trivy", Version: t.version, Ready: t.err == nil}
	if t.err != nil {
		e.Error = t.err.Error()
	}
	return e
}

type trivyReport struct {
	Metadata struct {
		RepoDigests []string
	}
	Results []struct {
		Target, Class, Type string
		Vulnerabilities     []struct {
			VulnerabilityID, PkgName, PkgPath, InstalledVersion, FixedVersion string
			Status, Severity, Title, Description, PrimaryURL                  string
			References                                                        []string
		}
	}
}

// maxTrivyReport bounds the report of one image.
const maxTrivyReport = 128 << 20

// Scan implements Engine.
func (t *Trivy) Scan(ctx context.Context, j *Job, report func(string, int)) ([]security.ResultsFinding, error) {
	ref, registry, err := scantarget.Image(j.Ref)
	if err != nil {
		return nil, err
	}
	proxy, err := StartProxy(RegistryDial(registry, net.DefaultResolver))
	if err != nil {
		return nil, err
	}
	defer proxy.Close()
	dir, remove, err := tempDir(t.WorkDir)
	if err != nil {
		return nil, err
	}
	defer remove()
	report("reading the image", 10)
	var out bytes.Buffer
	stderr, err := program(ctx, dir, []string{"HTTP_PROXY=" + proxy.URL(), "HTTPS_PROXY=" + proxy.URL(), "NO_PROXY="}, t.Path,
		[]string{"image", "--image-src", "remote", "--scanners", "vuln", "--format", "json", "--quiet", "--no-progress", "--disable-telemetry", "--skip-version-check",
			"--cache-dir", t.CacheDir, "--timeout", time.Until(j.DeadlineAt).Round(time.Second).String(), "--", ref},
		func(b []byte) error {
			if out.Len()+len(b) > maxTrivyReport {
				return errors.New("the report is too large")
			}
			out.Write(b)
			out.WriteByte('\n')
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("trivy: %w: %s", err, stderr)
	}
	return trivyFindings(out.Bytes())
}

// kernelHeaders are packages with the kernel's interface for compilers. They carry the version of a kernel, and so its vulnerabilities, but a
// container runs on the kernel of its host: nothing of them can be attacked, and there are hundreds.
var kernelHeaders = regexp.MustCompile(`^(?:linux-libc-dev|linux-headers(?:-.+)?|linux-kbuild-.+|kernel-headers)$`)

func trivyFindings(data []byte) ([]security.ResultsFinding, error) {
	var r trivyReport
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("trivy: unexpected report: %w", err)
	}
	if len(r.Results) == 0 {
		// An image without a package database and without a known lock file: nothing was compared with anything.
		return nil, incomplete("Trivy found no packages it knows in this image")
	}
	digest := strings.Join(r.Metadata.RepoDigests, " ")
	var list []security.ResultsFinding
	for _, res := range r.Results {
		for _, v := range res.Vulnerabilities {
			if res.Class == "os-pkgs" && kernelHeaders.MatchString(v.PkgName) {
				continue
			}
			sev := strings.ToLower(v.Severity)
			if !security.ValidSeverity(sev) {
				sev = security.SeverityLow // UNKNOWN
			}
			// What nobody can fix yet is reported only when it is critical: a distribution's image has hundreds of them.
			if v.FixedVersion == "" && sev != security.SeverityCritical {
				continue
			}
			// The version is not in it: an update that does not fix the problem does not make it a new one.
			item := v.PkgName
			if v.PkgPath != "" {
				item += " (" + v.PkgPath + ")"
			} else if res.Class == "lang-pkgs" {
				item += " (" + res.Target + ")"
			}
			fix := "No fixed version is known yet."
			if v.FixedVersion != "" {
				fix = "Update " + v.PkgName + " to " + v.FixedVersion + ", or rebuild the image on a base image that has it."
			}
			title := v.VulnerabilityID + " in " + v.PkgName
			if v.Title != "" {
				title += ": " + v.Title
			}
			list = append(list, security.ResultsFinding{RuleID: v.VulnerabilityID, Severity: sev, Title: title, Description: v.Description, Remediation: fix,
				References: append([]string{v.PrimaryURL}, v.References...), Item: item,
				Evidence: []security.ResultsEvidence{{Text: v.PkgName + " " + v.InstalledVersion + " is installed",
					Attributes: map[string]string{"installed": v.InstalledVersion, "fixed": v.FixedVersion, "status": v.Status, "image": digest}}}})
		}
	}
	return list, nil
}
