// Command openlog-security-agent watches a Linux host for what an intruder changes, starts and connects to, and reports it to openlog
// (docs/contracts/security-sensor.md). It listens on nothing and takes no commands.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/onuragtas/openlog/agents/security/internal/config"
	"github.com/onuragtas/openlog/agents/security/internal/kernel"
	"github.com/onuragtas/openlog/agents/security/internal/sensor"
	"github.com/onuragtas/openlog/agents/security/internal/version"
)

// exitConfig is for what does not fix itself. The unit does not restart on it (RestartPreventExitStatus).
const exitConfig = 78 // EX_CONFIG

func main() { os.Exit(run()) }

func run() int {
	showVersion := flag.Bool("version", false, "print version, commit and build date, then exit")
	selfTest := flag.Bool("self-test", false, "check the configuration, the host key and what this kernel allows, then exit; 0 when files can be watched and sent")
	checks := flag.Bool("checks", false, "look at how this host is set up, print what would be reported, then exit; nothing is sent")
	flag.Parse()
	if *showVersion {
		fmt.Printf("openlog-security-agent %s (commit %s, built %s)\n", version.Current(), orUnknown(version.Commit), orUnknown(version.Date))
		return 0
	}
	cfg, err := config.Load(os.Getenv)
	if *checks { // needs neither a key nor an endpoint
		if err := dropAmbient(); err != nil {
			fmt.Fprintf(os.Stderr, "capabilities: %v\n", err)
			return 1
		}
		return printChecks(&cfg)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuration: %v\n", err)
		return exitConfig
	}
	// What this process starts (rpm) gets none of its capabilities.
	if err := dropAmbient(); err != nil {
		fmt.Fprintf(os.Stderr, "capabilities: %v\n", err)
		return 1
	}
	if *selfTest {
		return test(cfg)
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level(cfg.LogLevel)}))
	s, err := sensor.New(cfg, version.Current(), log)
	if err != nil {
		fmt.Fprintf(os.Stderr, "start: %v\n", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	if err := s.Run(ctx); err != nil {
		log.Error("security sensor stopped", "error", err)
		return 1
	}
	log.Info("security sensor stopped")
	return 0
}

func test(cfg config.Config) int {
	code := 0
	fmt.Printf("endpoint:    %s\n", cfg.Endpoint)
	id, fingerprint, err := sensor.Identity(cfg)
	for range 20 { // right after an installation the infra agent is still starting
		if err == nil {
			break
		}
		time.Sleep(time.Second)
		id, fingerprint, err = sensor.Identity(cfg)
	}
	if err != nil {
		fmt.Printf("host key:    %v\n", err)
		code = 1
	} else {
		fmt.Printf("host key:    %s of host %s\n", fingerprint, id)
	}
	if src, err := kernel.Open(kernel.Options{Processes: cfg.Processes, Connections: cfg.Connections, Guard: len(cfg.Guarded) > 0}); err != nil {
		fmt.Printf("processes:   not watched: %v\n", err)
	} else {
		for part, err := range src.Missing {
			fmt.Printf("%-12s not watched: %v\n", part+":", err)
		}
		src.Close()
		fmt.Printf("processes:   %t\nconnections: %t\nudp:         %t %s\nattach:      %t %s\n", cfg.Processes, cfg.Connections, src.UDP, src.UDPNote, src.Attach, src.AttachNote)
	}
	return code
}

func printChecks(cfg *config.Config) int {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(sensor.Check(context.Background(), cfg)); err != nil {
		return 1
	}
	return 0
}

func orUnknown(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}

func level(s string) slog.Level {
	var l slog.Level
	if l.UnmarshalText([]byte(s)) != nil {
		return slog.LevelInfo
	}
	return l
}
