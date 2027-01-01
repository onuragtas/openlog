package security

import (
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/vuln"
)

func TestJudgeImage(t *testing.T) {
	now := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	env := func(kv ...string) map[string]string {
		m := map[string]string{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}
	pkg := func(name, severity string, exploited ...string) vuln.VulnerablePackage {
		return vuln.VulnerablePackage{Package: name, Version: "1", FixedIn: "2", Severity: severity, CVEs: append([]string{"CVE-1"}, exploited...), Exploited: exploited}
	}
	for name, c := range map[string]struct {
		x    runningImage
		want string
	}{
		"supported":               {runningImage{refs: []string{"postgres:16"}, versions: env("PG_VERSION", "16.15-1.pgdg13+1", "PG_MAJOR", "16"), osID: "debian", osVersion: "13"}, ""},
		"a database that ended":   {runningImage{refs: []string{"postgres:12"}, versions: env("PG_VERSION", "12.22-1", "PG_MAJOR", "12"), osID: "debian", osVersion: "10"}, "product_ended PostgreSQL 12"},
		"an epoch":                {runningImage{refs: []string{"mariadb"}, versions: env("MARIADB_VERSION", "1:10.5.29+maria~ubu2004")}, "product_ended MariaDB 10.5"},
		"built on node":           {runningImage{refs: []string{"shop/web:7"}, versions: env("NODE_VERSION", "18.20.8"), osID: "debian", osVersion: "12"}, "product_ended Node.js 18"},
		"a floating tag":          {runningImage{refs: []string{"nginx:latest"}}, ""},
		"only the tag":            {runningImage{refs: []string{"docker.io/library/python:3.8-slim"}}, "product_ended Python 3.8"},
		"somebody else's name":    {runningImage{refs: []string{"shop/python:3.8"}}, ""},
		"a registry with a port":  {runningImage{refs: []string{"registry.example.com:5000/shop/api"}}, ""},
		"a line that just ended":  {runningImage{refs: []string{"nginx:1.29"}}, ""}, // three releases a year
		"one that ended long ago": {runningImage{refs: []string{"nginx:1.25"}}, "product_ended nginx 1.25"},
		"an old system":           {runningImage{refs: []string{"shop/api:1"}, osID: "alpine", osVersion: "3.17.3", osName: "Alpine Linux v3.17"}, "os_ended Alpine Linux v3.17"},
		"Java":                    {runningImage{refs: []string{"shop/j:1"}, versions: env("JAVA_VERSION", "jdk-16.0.2+7")}, "product_ended Java 16"},
		"an old Go":               {runningImage{refs: []string{"shop/api:1"}, goVersion: "go1.21.5"}, "go_ended Go 1.21"},
		"a Go of last summer":     {runningImage{refs: []string{"shop/api:1"}, goVersion: "go1.25.1"}, ""},
		"fixable":                 {runningImage{refs: []string{"a"}, vulnerable: []vuln.VulnerablePackage{pkg("x", "high"), pkg("y", "medium")}}, "packages_high "},
		"critical":                {runningImage{refs: []string{"a"}, vulnerable: []vuln.VulnerablePackage{pkg("x", "high"), pkg("y", "critical")}}, "packages_critical "},
		"exploited":               {runningImage{refs: []string{"a"}, vulnerable: []vuln.VulnerablePackage{pkg("z", "medium", "CVE-9"), pkg("y", "critical")}}, "packages_exploited "},
		"nothing serious":         {runningImage{refs: []string{"a"}, vulnerable: []vuln.VulnerablePackage{pkg("y", "medium"), pkg("z", "low")}}, ""},
	} {
		var got []string
		for _, s := range judgeImage(&c.x, now) {
			got = append(got, s.state+" "+s.product)
			if s.state == ImageExploited && s.exploited != "CVE-9" {
				t.Errorf("%s: %+v", name, s)
			}
		}
		if strings.Join(got, ",") != c.want {
			t.Errorf("%s: %v, want %s", name, got, c.want)
		}
	}
}

func TestProductReleases(t *testing.T) {
	for _, p := range imageProducts {
		if len(productReleases[p.product]) == 0 {
			t.Errorf("%s has no release lines", p.product)
		}
		for line, end := range productReleases[p.product] {
			if _, err := time.Parse(time.DateOnly, end); err != nil {
				t.Errorf("%s %s: %v", p.product, line, err)
			}
		}
	}
}
