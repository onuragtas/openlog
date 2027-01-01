package reviewer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// What a person runs in the container (docs/operations/security-review.md). openlog has no sign-in for Claude Code: this starts Claude Code's own
// one in the terminal of the person, who talks to it and to Anthropic directly. What is typed there does not pass through this program, and
// what Claude Code keeps stays in its home directory in the volume of this container, in files that Claude Code makes readable for its own user
// only.

// touched is a file that the running reviewer looks at, to see at once that something changed.
func (c Config) touched() string { return filepath.Join(c.StateDir, "changed") }

func (c Config) touch() {
	_ = os.WriteFile(c.touched(), []byte(time.Now().UTC().Format(time.RFC3339)+"\n"), 0o600)
}

func (c Config) onlyClaude() error {
	if c.Tool != ToolClaude {
		return errors.New("this reviewer uses a command of your own (OPENLOG_REVIEWER_TOOL), which openlog cannot sign in")
	}
	return nil
}

// SignIn installs Claude Code when it is missing and starts its own sign-in with the arguments a person gave.
func SignIn(ctx context.Context, c Config, args []string, out io.Writer) error {
	if err := c.onlyClaude(); err != nil {
		return err
	}
	if err := Update(ctx, c, out); err != nil {
		if newInstaller(c.home()).installed() == "" {
			return err
		}
		fmt.Fprintln(out, err) // the version that is there can sign in too
	}
	fmt.Fprint(out, "\nClaude Code now asks you to sign in. This is between you and Anthropic: openlog does not see or store what you enter.\n"+
		"If no browser opens, open the address it shows on any device and paste the code here.\n\n")
	if err := c.interactive(ctx, append([]string{"auth", "login"}, args...)); err != nil {
		return fmt.Errorf("the sign-in did not finish: %w", err)
	}
	c.touch()
	return Status(ctx, c, out)
}

// SignOut starts Claude Code's own sign-out.
func SignOut(ctx context.Context, c Config, _ io.Writer) error {
	if err := c.onlyClaude(); err != nil {
		return err
	}
	defer c.touch()
	return c.interactive(ctx, []string{"auth", "logout"})
}

// interactive gives Claude Code the terminal.
func (c Config) interactive(ctx context.Context, args []string) error {
	dir, remove, err := workDir()
	if err != nil {
		return err
	}
	defer remove()
	env := toolEnv(c.home(), dir, claudeEnv...)
	if t := os.Getenv("TERM"); t != "" {
		env = append(env, "TERM="+t)
	}
	cmd := exec.CommandContext(ctx, (&claudeCode{home: c.home()}).path(), args...)
	cmd.Dir, cmd.Env = dir, env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// Update gets the newest version of Claude Code.
func Update(ctx context.Context, c Config, out io.Writer) error {
	if err := c.onlyClaude(); err != nil {
		return err
	}
	unlock, err := c.lock(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	if err := os.MkdirAll(c.home(), 0o700); err != nil {
		return err
	}
	v, err := newInstaller(c.home()).install(ctx, func(s string) { fmt.Fprintln(out, s) })
	if err != nil {
		return fmt.Errorf("Claude Code could not be installed: %w", err) //nolint:staticcheck // a name
	}
	c.touch()
	fmt.Fprintf(out, "Claude Code: %s\n", v)
	return nil
}

// Status says whether the reviewer could work. It sends nothing to anybody but Claude Code's own question whether it is signed in.
func Status(ctx context.Context, c Config, out io.Writer) error {
	if c.Tool == ToolCommand {
		_, err := exec.LookPath(c.Command[0])
		fmt.Fprintf(out, "Command: %s\n", c.Command[0])
		return err
	}
	v := newInstaller(c.home()).installed()
	if v == "" {
		fmt.Fprintln(out, "Claude Code: not installed. Run: openlog-reviewer sign-in")
		return errors.New("not installed")
	}
	fmt.Fprintf(out, "Claude Code: %s\n", v)
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	ok, err := (&claudeCode{home: c.home()}).signedIn(ctx)
	switch {
	case err != nil:
		fmt.Fprintln(out, "Signed in: not known, because Claude Code did not start")
		return err
	case !ok:
		fmt.Fprintln(out, "Signed in: no. Run: openlog-reviewer sign-in")
		return errors.New("not signed in")
	}
	fmt.Fprintln(out, "Signed in: yes")
	return nil
}
