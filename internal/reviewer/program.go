package reviewer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"github.com/onuragtas/openlog/internal/confine"
)

const (
	maxOutput = 2 << 20
	maxStderr = 8 << 10
	// toolPath: system directories only. The home of the tool, which it can write, is not in it.
	toolPath = "/usr/local/bin:/usr/bin:/bin"
)

// program is how a tool is started: in a directory of its own, with an environment that is made here and not inherited (the one of this process
// has openlog's token), with the lowest priority, and, where the kernel can, without a way to other ports than the ones it needs. Its
// whole process group ends with ctx.
type program struct {
	path  string
	args  []string
	env   []string
	dir   string
	ports []uint16
}

func (p program) command(ctx context.Context) *exec.Cmd {
	path, args := confine.Command(p.path, p.args, confine.Limits{Ports: p.ports, Yield: true})
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir, cmd.Env = p.dir, p.env
	cmd.WaitDelay = 5 * time.Second
	confine.OwnGroup(cmd)
	return cmd
}

var errOutput = errors.New("the tool wrote more than a review can hold")

// run starts the program with input on standard input and returns what it wrote.
func (p program) run(ctx context.Context, input string) (stdout []byte, stderr string, err error) {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	cmd := p.command(ctx)
	out, errs := &capped{max: maxOutput, over: func() { stop(errOutput) }}, &capped{max: maxStderr}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader([]byte(input)), out, errs
	err = cmd.Run()
	if ctx.Err() != nil {
		err = context.Cause(ctx)
	}
	return out.bytes(), forLog(errs.bytes()), err
}

// toolEnv is the whole environment of a tool.
func toolEnv(home, tmp string, more ...string) []string {
	return append([]string{"PATH=" + toolPath, "HOME=" + home, "TMPDIR=" + tmp, "LANG=C.UTF-8", "NO_COLOR=1"}, more...)
}

// workDir makes the directory of one review, which is removed with it.
func workDir() (string, func(), error) {
	dir, err := os.MkdirTemp("", "review-") // mode 0700, on the container's tmpfs
	if err != nil {
		return "", nil, err
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	return dir, func() { _ = os.RemoveAll(dir) }, nil
}

// secretShape is what keys and tokens of providers look like.
var secretShape = regexp.MustCompile(`(?i)(sk-[a-z0-9_-]{8,}|bearer\s+\S+|eyJ[\w-]{10,}\.[\w.-]+)`)

// forLog makes a line of a tool's messages fit for this container's log. They go nowhere else.
func forLog(b []byte) string {
	return clip(string(bytes.Join(bytes.Fields(secretShape.ReplaceAll(b, []byte("***"))), []byte(" "))), 1000)
}

// capped keeps the first max bytes, and calls over once when there are more.
type capped struct {
	mu   sync.Mutex
	buf  bytes.Buffer
	max  int
	full bool
	over func()
}

func (w *capped) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	room := w.max - w.buf.Len()
	if len(p) <= room {
		return w.buf.Write(p)
	}
	w.buf.Write(p[:max(room, 0)])
	if !w.full && w.over != nil {
		w.over()
	}
	w.full = true
	return len(p), nil
}

func (w *capped) bytes() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return bytes.Clone(w.buf.Bytes())
}

var _ io.Writer = (*capped)(nil)
