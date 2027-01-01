// Command openlog-reviewer makes the reviews of security findings that organizations want from a tool of the operator's own, such as Claude Code,
// instead of with an API key (docs/contracts/security-review.md §11, D-184). It is part of every installation and does nothing until somebody
// chooses it in the console. It talks to the openlog API with the installation's token, opens no port, and has no access to databases or Docker.
//
//	openlog-reviewer             run
//	openlog-reviewer sign-in     install Claude Code when it is missing, and start its own sign-in (arguments go to `claude auth login`)
//	openlog-reviewer sign-out    start Claude Code's own sign-out
//	openlog-reviewer status      say whether the tool is there and signed in
//	openlog-reviewer update      get the newest version of Claude Code now
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/onuragtas/openlog/internal/confine"
	"github.com/onuragtas/openlog/internal/logging"
	"github.com/onuragtas/openlog/internal/reviewer"
	"github.com/onuragtas/openlog/internal/version"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == reviewer.QuestionsArg { // a tool starting its MCP server
		if err := reviewer.Bridge(os.Args[2], os.Stdin, os.Stdout); err != nil {
			os.Exit(1)
		}
		return
	}
	if err := confine.Protect(); err != nil { // before anything else: the installation's token is in this environment
		fmt.Fprintf(os.Stderr, "openlog-reviewer: cannot hide its memory from the programs it starts: %v\n", err)
		os.Exit(1)
	}
	if len(os.Args) > 2 && os.Args[1] == confine.Arg { // the reviewer starting its tool
		fmt.Fprintln(os.Stderr, confine.Exec(os.Args[2:]))
		os.Exit(126)
	}
	cfg, err := reviewer.LoadConfig(os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "openlog-reviewer: configuration error: %v\n", err)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if len(os.Args) > 1 {
		if err := command(ctx, cfg, os.Args[1], os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "openlog-reviewer: %v\n", err)
			os.Exit(1) //nolint:gocritic // stop has nothing to do
		}
		return
	}
	log := logging.New(cfg.LogLevel, "openlog-reviewer")
	r, err := reviewer.NewRunner(cfg, log)
	if err != nil {
		log.Error("cannot start", "err", err)
		os.Exit(1)
	}
	log.Info("reviewer started", "version", version.String(), "api", cfg.APIURL, "instance", cfg.Instance, "tool", cfg.Tool)
	if err := confine.CanLimitPorts(); err != nil {
		log.Info("the kernel does not limit which ports the tool can connect to", "err", err)
	}
	if err := r.Run(ctx); err != nil {
		log.Error("reviewer failed", "err", err)
		os.Exit(1)
	}
	log.Info("stopped")
}

func command(ctx context.Context, cfg reviewer.Config, name string, args []string) error {
	switch name {
	case "sign-in":
		return reviewer.SignIn(ctx, cfg, args, os.Stdout)
	case "sign-out":
		return reviewer.SignOut(ctx, cfg, os.Stdout)
	case "status":
		return reviewer.Status(ctx, cfg, os.Stdout)
	case "update":
		return reviewer.Update(ctx, cfg, os.Stdout)
	case "version", "-version", "--version":
		fmt.Printf("openlog-reviewer %s (commit %s, built %s)\n", version.String(), version.Commit, version.Date)
		return nil
	}
	return fmt.Errorf("unknown command %q; known are sign-in, sign-out, status, update and version", name)
}
