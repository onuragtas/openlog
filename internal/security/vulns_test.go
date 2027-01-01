package security

import (
	"strings"
	"testing"
)

func TestExploitedPackageText(t *testing.T) {
	p := ExploitedPackage{Package: "openssl", Version: "3.0.2", CVEs: []string{"CVE-1", "CVE-2", "CVE-3", "CVE-4", "CVE-5", "CVE-6", "CVE-7"}, FixedIn: "3.0.3"}
	if got := p.text(); got != "openssl 3.0.2 is affected by CVE-1, CVE-2, CVE-3, CVE-4, CVE-5 and 2 more. Update to 3.0.3." {
		t.Errorf("%q", got)
	}
	p.CVEs, p.Kernel = p.CVEs[:1], true
	if got := p.text(); !strings.Contains(got, "reboot") {
		t.Errorf("%q", got)
	}
	p.Kernel, p.Dropped = false, []string{"libssl-old"}
	if got := p.text(); !strings.Contains(got, "without libssl-old now. Remove it") || strings.Contains(got, "Update to") {
		t.Errorf("%q", got)
	}
	p.FixedIn = ""
	if got := p.text(); !strings.HasSuffix(got, "no update for it.") {
		t.Errorf("%q", got)
	}
	if n := (notifiable{kind: KindState, severity: SeverityHigh, urgent: true}); !n.immediate(SeverityHigh) {
		t.Error("waits for the digest")
	}
}
