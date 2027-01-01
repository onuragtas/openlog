// Command openlog-scanner runs the security scans that openlog hands out and sends back what they found (docs/contracts/scanner.md,
// D-162). It is optional and ships as its own image (Dockerfile target `scanner`). It talks to the openlog API with a key of the role
// scanner, opens no port, and has no access to openlog's databases, to Kafka or to Docker.
//
//	openlog-scanner               run
//	openlog-scanner -enroll       exchange the one-time code on standard input for a key, keep it and exit (D-170)
//	openlog-scanner -healthcheck  exit 0 while the running scanner moves
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/onuragtas/openlog/internal/confine"
	"github.com/onuragtas/openlog/internal/logging"
	"github.com/onuragtas/openlog/internal/scanner"
	"github.com/onuragtas/openlog/internal/version"
)

func main() {
	if err := confine.Protect(); err != nil { // before anything else: the health check has the key in its environment too
		fmt.Fprintf(os.Stderr, "openlog-scanner: cannot hide its memory from the programs it starts: %v\n", err)
		os.Exit(1)
	}
	if len(os.Args) > 2 && os.Args[1] == scanner.SandboxArg { // the scanner starting one of its programs
		fmt.Fprintln(os.Stderr, confine.Exec(os.Args[2:]))
		os.Exit(126)
	}
	enroll := flag.Bool("enroll", false, "exchange the one-time code on standard input for a key and exit")
	healthcheck := flag.Bool("healthcheck", false, "check that the running scanner moves")
	printVersion := flag.Bool("version", false, "print the version")
	flag.Parse()
	if *printVersion {
		fmt.Printf("openlog-scanner %s (commit %s, built %s)\n", version.String(), version.Commit, version.Date)
		return
	}
	cfg, err := scanner.LoadConfig(os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "openlog-scanner: configuration error: %v\n", err)
		os.Exit(2)
	}
	if *healthcheck {
		if err := scanner.Healthy(cfg.AliveFile, 2*cfg.PollInterval+3*time.Minute); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if *enroll {
		if err := scanner.Enroll(ctx, cfg, os.Stdin, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "openlog-scanner: %v\n", err)
			os.Exit(1) //nolint:gocritic // stop has nothing to do
		}
		return
	}
	log := logging.New(cfg.LogLevel, "openlog-scanner")
	if err := confine.CanHide(); err != nil && cfg.APIKey == "" {
		log.Warn("the programs the scanner starts could read its key file: the kernel does not keep them from it", "err", err)
	}
	log.Info("scanner started", "version", version.String(), "api", cfg.APIURL, "instance", cfg.Instance)
	if err := scanner.NewRunner(cfg, log).Run(ctx); err != nil {
		log.Error("scanner failed", "err", err)
		os.Exit(1)
	}
	log.Info("stopped")
}
