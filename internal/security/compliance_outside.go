package security

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// The place of the rules about accounts, domains, images and the view from outside in the compliance view (D-187). The map itself is in compliance.go.

// outsideRules are their titles and the controls that each watches a part of.
var outsideRules = []struct {
	name     string
	title    Text
	cis, iso []string
}{
	{"github-access-key", Text{"New SSH key on a GitHub account", "GitHub hesabında yeni SSH anahtarı"}, []string{"5.1"}, []string{"A.5.17", "A.8.4"}},
	{"github-signing-key", Text{"New signing key on a GitHub account", "GitHub hesabında yeni imza anahtarı"}, []string{"5.1"}, []string{"A.5.17", "A.8.4"}},
	{"github-email", Text{"New e-mail address on a GitHub account", "GitHub hesabında yeni e-posta adresi"}, []string{"5.1"}, []string{"A.5.17", "A.8.4"}},
	{"github-app", Text{"New app in a GitHub organization", "GitHub organizasyonunda yeni uygulama"}, []string{"5.1"}, []string{"A.5.18", "A.8.4"}},
	{"github-member", Text{"New member of a GitHub organization", "GitHub organizasyonunda yeni üye"}, []string{"5.1"}, []string{"A.5.18", "A.8.4"}},
	{"github-collaborator", Text{"Access to a GitHub repository", "GitHub reposuna erişim"}, []string{"5.1"}, []string{"A.5.18", "A.8.4"}},
	{"github-deploy-key", Text{"New deploy key on GitHub", "GitHub'da yeni deploy key"}, []string{"5.1"}, []string{"A.5.18", "A.8.4"}},
	{"github-webhook", Text{"New webhook on GitHub", "GitHub'da yeni webhook"}, []string{"16.1"}, []string{"A.8.4"}},
	{"github-repository-public", Text{"Repository made public", "Herkese açılan repo"}, []string{"16.1"}, []string{"A.8.4"}},
	{"github-repository-new-public", Text{"New public repository", "Yeni herkese açık repo"}, []string{"16.1"}, []string{"A.8.4"}},
	{"github-repository-gone", Text{"Repository gone", "Yok olan repo"}, []string{"16.1"}, []string{"A.8.4"}},
	{"github-workflow-changed", Text{"Workflow changed without a pull request", "Pull request olmadan değişen workflow"}, []string{"16.1"}, []string{"A.8.4"}},
	{"github-workflow-stranger", Text{"Workflow changed by somebody new", "Yeni birinin değiştirdiği workflow"}, []string{"16.1"}, []string{"A.8.4"}},
	{"github-clone-spike", Text{"Repository cloned unusually often", "Alışılmadık sıklıkta klonlanan repo"}, []string{"16.1"}, []string{"A.8.4", "A.8.16"}},
	{"domain-name-servers", Text{"Name servers of a domain changed", "Alan adının isim sunucuları değişti"}, []string{"9.5"}, []string{"A.5.14"}},
	{"domain-mail-servers", Text{"Mail servers of a domain changed", "Alan adının posta sunucuları değişti"}, []string{"9.5"}, []string{"A.5.14"}},
	{"domain-certificate-name", Text{"Certificate for a new name", "Yeni bir ad için sertifika"}, []string{"9.5"}, []string{"A.5.14"}},
	{"domain-lookalike-active", Text{"Similar domain name in use", "Kullanılan benzer alan adı"}, []string{"9.5"}, []string{"A.5.14"}},
	{"domain-lookalike-registered", Text{"Similar domain name registered", "Kaydedilen benzer alan adı"}, []string{"9.5"}, []string{"A.5.14"}},
	{"machine-port-new", Text{"New port on a machine without an agent", "Agent'ı olmayan makinede yeni port"}, []string{"1.1"}, []string{"A.5.9"}},
	{"app-exploited-library", Text{"Application library with an exploited flaw", "Açığı istismar edilen uygulama kütüphanesi"}, []string{"7.7", "16.5"}, []string{"A.8.8"}},
	{"exposure-sensitive-port", Text{"Database or admin service open to the internet", "İnternete açık veritabanı ya da yönetim servisi"}, []string{"7.6", "4.1"}, []string{"A.8.9"}},
	{"exposure-port", Text{"Unexpected port open to the internet", "İnternete açık beklenmeyen port"}, []string{"7.6", "4.1"}, []string{"A.8.9"}},
	{"exposure-vulnerability", Text{"Vulnerabilities visible from the internet", "İnternetten görünen açıklar"}, []string{"7.6"}, []string{"A.8.8"}},
	{"image-exploited-package", Text{"Image with an exploited flaw", "Açığı istismar edilen imaj"}, []string{"7.5", "7.7"}, []string{"A.8.8"}},
	{"image-critical-packages", Text{"Image with critical vulnerabilities", "Kritik açıkları olan imaj"}, []string{"7.5", "7.7"}, []string{"A.8.8"}},
	{"image-outdated-packages", Text{"Image with serious vulnerabilities", "Ciddi açıkları olan imaj"}, []string{"7.5", "7.7"}, []string{"A.8.8"}},
	{"image-unsupported", Text{"Image of an unsupported version", "Desteklenmeyen sürümün imajı"}, []string{"2.2"}, []string{"A.8.8"}},
	{"image-os-unsupported", Text{"Image on an unsupported system", "Desteklenmeyen sistem üzerindeki imaj"}, []string{"2.2"}, []string{"A.8.8"}},
	{"image-go-unsupported", Text{"Program built with an old Go", "Eski Go ile derlenmiş program"}, []string{"2.2"}, []string{"A.8.8"}},
}

// outsideControls are controls that nothing else watches.
var outsideControls = map[string][]controlSpec{
	"cis-v8":         {{"16.1", Text{"Develop software in a secure way", "Yazılımı güvenli biçimde geliştir"}, nil}},
	"iso-27001-2022": {{"A.8.4", Text{"Limit access to source code", "Kaynak koda erişimi sınırla"}, nil}},
}

func init() {
	for i := range frameworks {
		f := &frameworks[i]
		f.controls = append(f.controls, outsideControls[f.id]...)
		for _, r := range outsideRules {
			id := "rule:" + builtinPrefix + r.name
			checkTitles[id] = r.title
			in := r.cis
			if f.id == "iso-27001-2022" {
				in = r.iso
			}
			for j := range f.controls {
				if c := &f.controls[j]; slices.Contains(in, c.id) {
					c.checks = append(slices.Clone(c.checks), id)
				}
			}
		}
		slices.SortStableFunc(f.controls, func(a, b controlSpec) int { return compareControls(a.id, b.id) })
	}
}

// compareControls orders 5.4 before 5.14, and A.8.9 before A.8.16.
func compareControls(a, b string) int {
	return slices.CompareFunc(strings.Split(a, "."), strings.Split(b, "."), func(x, y string) int {
		if len(x) != len(y) {
			return len(x) - len(y)
		}
		return strings.Compare(x, y)
	})
}

// outsideData says which of these rules have something to look at.
func (s *Store) outsideData(ctx context.Context, orgID string, now time.Time) (func(name, category string) bool, error) {
	var github, domain, apps, images, exposure, ports bool
	if err := s.pool.QueryRow(ctx, `SELECT coalesce(bool_or(scan = $3), false), coalesce(bool_or(scan = $4), false),
			EXISTS (SELECT 1 FROM security_scan_fact_sets f JOIN network_discovery d ON d.org_id = f.org_id AND d.alert_new WHERE f.org_id = $1 AND f.kind = $5 AND f.seen_at > $6)
		FROM security_scan_fact_sets WHERE org_id = $1 AND seen_at > $2`, orgID, now.Add(-48*time.Hour), scantarget.ScanGitHub, scantarget.ScanDomain, FactMachinePort, now.Add(-scanFresh)).
		Scan(&github, &domain, &ports); err != nil {
		return nil, err
	}
	// The libraries are matched once their advisories were downloaded, which begins with the first application that lists any.
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM vulnerability_sync WHERE source = 'osv-apps' AND succeeded_at > $1)`, now.Add(-7*24*time.Hour)).Scan(&apps); err != nil {
		return nil, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM container_images c JOIN organizations o ON o.tenant_id = c.tenant_id WHERE o.id = $1 AND c.matched_at > $2)`, orgID, now.Add(-imageFresh)).Scan(&images); err != nil {
		return nil, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_exposure WHERE org_id = $1 AND answered_at > $2)`, orgID, now.Add(-2*exposureAsk)).Scan(&exposure); err != nil {
		return nil, err
	}
	return func(name, category string) bool {
		if category == CategoryExposure {
			return exposure
		}
		if category == CategoryImage {
			return images
		}
		if strings.HasPrefix(name, "app-") {
			return apps
		}
		if category == CategoryScanChange && strings.HasPrefix(name, "github-") {
			return github
		}
		if name == "machine-port-new" {
			return ports
		}
		return category == CategoryScanChange && domain
	}, nil
}
