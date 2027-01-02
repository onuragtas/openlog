package config

import (
	"strings"
	"testing"
	"time"
)

func TestEBPFProfilerValidate(t *testing.T) {
	def := defaultEBPFProfiler()
	if errs := def.validate("ebpf_profiler"); len(errs) != 0 {
		t.Fatalf("the default configuration is invalid: %v", errs)
	}
	// What is installed is kept current, and nothing is installed where there is none (D-191).
	if def.Mode != EBPFProfilerModeUpdate {
		t.Errorf("default mode = %q, want %q", def.Mode, EBPFProfilerModeUpdate)
	}
	if def.Version != EBPFProfilerVersionAgent {
		t.Errorf("default version = %q, want %q", def.Version, EBPFProfilerVersionAgent)
	}

	for _, c := range []struct {
		mut  func(*EBPFProfilerConfig)
		want string
	}{
		{func(c *EBPFProfilerConfig) { c.Mode = "sometimes" }, "ebpf_profiler.mode"},
		{func(c *EBPFProfilerConfig) { c.Version = "" }, "ebpf_profiler.version"},
		{func(c *EBPFProfilerConfig) { c.HealthCheckAfter = Duration(time.Second) }, "health_check_after"},
		{func(c *EBPFProfilerConfig) { c.InstallRoot = "" }, "install_root"},
	} {
		cfg := def
		c.mut(&cfg)
		errs := cfg.validate("ebpf_profiler")
		if len(errs) == 0 {
			t.Errorf("expected an error mentioning %q", c.want)
			continue
		}
		found := false
		for _, e := range errs {
			if strings.Contains(e.Error(), c.want) {
				found = true
			}
		}
		if !found {
			t.Errorf("errors %v mention none of %q", errs, c.want)
		}
	}
}

// Every config.yaml of a package up to 0.1.177 says "auto", written by nobody: on a host whose owner removed the profiler it must not bring it back.
func TestEBPFProfilerShippedModeIsNoDecision(t *testing.T) {
	shipped := "license_key: \"k\"\nebpf_profiler:                   # keeps the whole-host CPU profiler current (docs/contracts/ebpf-profiler.md, D-149)\n" +
		"  mode: auto                     # auto = install/upgrade where no package owns it; manual = report only; off = remove the managed install\n" +
		"  version: agent                 # agent = this agent's version, or e.g. 0.9.1\n"
	for file, want := range map[string]string{
		shipped:                            EBPFProfilerModeUpdate,
		"ebpf_profiler:\n  mode: auto\n":   EBPFProfilerModeAuto,
		"ebpf_profiler:\n  mode: manual\n": EBPFProfilerModeManual,
		"ebpf_profiler:\n  mode: off\n":    EBPFProfilerModeOff,
		strings.Replace(shipped, "mode: auto  ", "mode: manual", 1): EBPFProfilerModeManual,
		"license_key: k\n": EBPFProfilerModeUpdate,
	} {
		c := Default()
		if err := Parse([]byte(file), c); err != nil {
			t.Fatal(err)
		}
		if c.EBPFProfiler.Mode != want {
			t.Errorf("mode %q, want %q, for\n%s", c.EBPFProfiler.Mode, want, file)
		}
	}
}
