package app

import (
	"strings"
	"testing"

	"github.com/onuragtas/openlog/internal/diskspace"
	"github.com/onuragtas/openlog/internal/store/postgres"
)

func TestInstallationProblem(t *testing.T) {
	ok, bad := "", "storage_writes: writes to ClickHouse fail"
	in := func(component string, problem *string) postgres.InstanceHealth {
		return postgres.InstanceHealth{Component: component, InstanceID: component + "-1", Problem: problem}
	}
	for _, tc := range []struct {
		name      string
		instances []postgres.InstanceHealth
		self      string
		want      string // "" = works
	}{
		{"all in one", []postgres.InstanceHealth{in("openlog-allinone", &ok)}, "", ""},
		{"all in one that cannot write", []postgres.InstanceHealth{in("openlog-allinone", &bad)}, "", "storage_writes"},
		{"the leader itself", []postgres.InstanceHealth{in("openlog-allinone", &ok)}, "clickhouse: down", "clickhouse: down"},
		{"separate services", []postgres.InstanceHealth{in("openlog-api", &ok), in("openlog-ingest", &ok), in("openlog-processor", &ok)}, "", ""},
		{"an older release says nothing", []postgres.InstanceHealth{in("openlog-ingest", nil), in("openlog-processor", nil)}, "", ""},
		{"one ingest of two", []postgres.InstanceHealth{in("openlog-ingest", &bad), in("openlog-ingest", &ok), in("openlog-processor", &ok)}, "", ""},
		{"no ingest works", []postgres.InstanceHealth{in("openlog-ingest", &bad), in("openlog-processor", &ok)}, "", "openlog-ingest-1"},
		{"one processor of two", []postgres.InstanceHealth{in("openlog-ingest", &ok), in("openlog-processor", &ok), in("openlog-processor", &bad)}, "", "storage_writes"},
		{"processor gone", []postgres.InstanceHealth{in("openlog-api", &ok), in("openlog-ingest", &ok)}, "", "no running processor"},
		{"ingest gone", []postgres.InstanceHealth{in("openlog-processor", &ok)}, "", "no running ingest"},
	} {
		got := installationProblem(tc.instances, tc.self)
		if (got == "") != (tc.want == "") || !strings.Contains(got, tc.want) {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestDiskNotice(t *testing.T) {
	d := diskspace.Disk{Host: "clickhouse", Name: "default", Free: 8 << 30, Total: 100 << 30}
	if n := diskNotice(d, 90, 90); !n.Critical || n.Level != 90 || !strings.Contains(n.Summary, "92% full: 8.0 GiB of 100.0 GiB free") {
		t.Errorf("%+v", n)
	}
	if n := diskNotice(d, 80, 90); n.Critical || !strings.Contains(n.Title, "filling") {
		t.Errorf("%+v", n)
	}
	if n := diskNotice(d, 0, 90); n.Level != 0 || n.Critical || !strings.Contains(n.Summary, "below the warning level") {
		t.Errorf("%+v", n)
	}
}
