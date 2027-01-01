package reviewer

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
)

// command is any other program that speaks the protocol of docs/contracts/security-review.md §12: one JSON object per line. It is started for each
// review, gets the work in the first line, may ask questions, and ends with its answer.
type command struct {
	argv  []string
	home  string
	ports []uint16
	log   *slog.Logger
}

// commandWork is the first line.
type commandWork struct {
	Type    string `json:"type"` // review
	Version int    `json:"version"`
	*Work
}

// commandLine is a line of the program: a question or the answer.
type commandLine struct {
	Type string `json:"type"` // question, answer

	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`

	Answer json.RawMessage `json:"answer"`
	Model  string          `json:"model"`
	Usage  Usage           `json:"usage"`
}

type commandReply struct {
	Type string `json:"type"` // reply
	ID   string `json:"id"`
	*Reply
}

func (c *command) run(ctx context.Context, w *Work, ask Ask) outcome {
	out, err := c.talk(ctx, w, ask)
	switch {
	case ctx.Err() != nil:
		return outcome{Code: codeTimeout}
	case errors.Is(err, errOutput), errors.Is(err, errProtocol):
		c.log.Warn("the command did not keep to the protocol", "err", err)
		return outcome{Code: codeInvalid}
	case err != nil:
		c.log.Error("the command failed", "err", err)
		return outcome{Code: codeFailed}
	}
	return *out
}

var errProtocol = errors.New("its output is not a line of JSON with the type question or answer")

func (c *command) talk(ctx context.Context, w *Work, ask Ask) (*outcome, error) {
	dir, remove, err := workDir()
	if err != nil {
		return nil, err
	}
	defer remove()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := program{path: c.argv[0], args: c.argv[1:], env: toolEnv(c.home, dir), dir: dir, ports: c.ports}.command(ctx)
	stderr := &capped{max: maxStderr}
	cmd.Stderr = stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done, terr := c.exchange(ctx, json.NewEncoder(in), stdout, w, ask)
	_ = in.Close()
	cancel() // after its answer, or after it broke the protocol, there is nothing left to do for it
	_ = cmd.Wait()
	if terr != nil && len(stderr.bytes()) > 0 {
		c.log.Warn("the command said", "stderr", forLog(stderr.bytes()))
	}
	return done, terr
}

func (c *command) exchange(ctx context.Context, enc *json.Encoder, stdout io.Reader, w *Work, ask Ask) (*outcome, error) {
	if err := enc.Encode(commandWork{"review", 1, w}); err != nil {
		return nil, err
	}
	sc := bufio.NewScanner(io.LimitReader(stdout, maxOutput))
	sc.Buffer(make([]byte, 64<<10), maxOutput)
	for sc.Scan() {
		var l commandLine
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			return nil, errProtocol
		}
		switch l.Type {
		case "answer":
			return &outcome{Answer: l.Answer, Model: l.Model, Usage: l.Usage}, nil
		case "question":
			reply, err := ask(ctx, l.Name, l.Input)
			if err != nil {
				return nil, err
			}
			if err := enc.Encode(commandReply{"reply", l.ID, reply}); err != nil {
				return nil, err
			}
		default:
			return nil, errProtocol
		}
	}
	if sc.Err() != nil {
		return nil, sc.Err()
	}
	return nil, errors.New("it ended without an answer")
}
