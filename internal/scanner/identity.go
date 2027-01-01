package scanner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/version"
)

// Who the scanner is to openlog (docs/contracts/scanner.md §9, D-170). Its API key comes from the environment, or it exchanged a one-time
// code for one and keeps it in its state directory. Nothing of this is ever logged or printed but the scanner's name.

// credentials is the file in the state directory.
type credentials struct {
	// APIURL is where the key belongs. With another address configured it is not used: the key goes nowhere but where it came from.
	APIURL       string `json:"api_url"`
	APIKey       string `json:"api_key"`
	Instance     string `json:"instance"`
	Organization string `json:"organization"`
}

const credentialsFile = "credentials.json"

func loadCredentials(dir string) (*credentials, error) {
	b, err := os.ReadFile(filepath.Join(dir, credentialsFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var c credentials
	if json.Unmarshal(b, &c) != nil || c.APIKey == "" || c.APIURL == "" {
		return nil, fmt.Errorf("%s is damaged; %s", filepath.Join(dir, credentialsFile), newCode)
	}
	return &c, nil
}

// credentialsWriter holds the place of the file. It is opened before a code is used up, because a key that cannot be kept is lost.
type credentialsWriter struct {
	dir string
	tmp *os.File
}

func newCredentialsWriter(dir string) (*credentialsWriter, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("the key could not be kept: %w", err)
	}
	f, err := os.CreateTemp(dir, ".credentials-") // mode 0600
	if err != nil {
		return nil, fmt.Errorf("the key could not be kept, %s has to be a volume that user %d can write: %w", dir, os.Getuid(), err)
	}
	return &credentialsWriter{dir, f}, nil
}

func (w *credentialsWriter) abort() { _ = w.tmp.Close(); _ = os.Remove(w.tmp.Name()) }

func (w *credentialsWriter) save(c credentials) error {
	defer w.abort()
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if _, err := w.tmp.Write(b); err != nil {
		return err
	}
	if err := errors.Join(w.tmp.Sync(), w.tmp.Close()); err != nil {
		return err
	}
	return os.Rename(w.tmp.Name(), filepath.Join(w.dir, credentialsFile))
}

const (
	newCode  = "create a new code in the console under Security > Scanner and run the command it shows"
	setUp    = "this scanner has no key yet; " + newCode
	oldOwner = "openlog no longer accepts this scanner's key: the scanner was removed in the console, or its key was revoked. It will not ask again. To use it again, " + newCode
	oldKey   = "openlog does not accept OPENLOG_SCANNER_API_KEY: the key was revoked or is not complete. It will not ask again. Set a new key and create the container again, or remove the variable and " + newCode
	moved    = "the stored key belongs to %s and is not sent to %s; %s"
)

// unauthorized reports whether openlog itself refused the key. A proxy in front of it that wants a login answers 401 too, but not like this.
func unauthorized(err error) bool {
	var se *statusError
	return errors.As(err, &se) && se.status == http.StatusUnauthorized && se.code == "unauthenticated"
}

// enroll exchanges code for a key and keeps it.
func enroll(ctx context.Context, cfg Config, code string) (*credentials, error) {
	w, err := newCredentialsWriter(cfg.StateDir)
	if err != nil {
		return nil, err
	}
	var out struct {
		APIKey       string `json:"api_key"`
		Instance     string `json:"instance"`
		Organization string `json:"organization"`
	}
	err = NewClient(cfg.APIURL, "").post(ctx, "/scanner/enroll", map[string]string{"code": code, "instance": cfg.Instance, "version": version.String()}, &out)
	if err == nil && out.APIKey == "" {
		err = errors.New("the answer has no key; is this the address of openlog?")
	}
	if err != nil {
		w.abort()
		return nil, err
	}
	c := credentials{APIURL: cfg.APIURL, APIKey: out.APIKey, Instance: out.Instance, Organization: out.Organization}
	if err := w.save(c); err != nil {
		return nil, fmt.Errorf("the code was used but the key could not be kept (%w). Remove the scanner %q in the console and %s", err, out.Instance, newCode)
	}
	return &c, nil
}

// explain says what an answer to an exchange means for somebody who looks at a terminal or a log.
func explain(err error, apiURL string) string {
	var se *statusError
	if !errors.As(err, &se) {
		return fmt.Sprintf("cannot reach openlog at %s: %v", apiURL, err)
	}
	switch {
	case se.status == http.StatusNotFound:
		return fmt.Sprintf("%s does not know how to set up a scanner: openlog is older than the scanner, or this is not its address", apiURL)
	case se.status/100 == 3:
		return fmt.Sprintf("%s answers with a redirect; use the address it leads to", apiURL)
	case se.message != "":
		return se.message
	}
	return err.Error()
}

// lasting reports whether the same code will be refused again. Some older openlog in a rolling update answers 404.
func lasting(err error) bool { return final(err) && !errors.Is(err, errNotFound) }

var errNotFound = &statusError{status: http.StatusNotFound}

// Is makes two answers with the same status equal.
func (e *statusError) Is(target error) bool {
	t, ok := target.(*statusError) //nolint:errorlint // compares one link of the chain
	return ok && t.status == e.status && t.message == ""
}

// Enroll is `openlog-scanner -enroll`: it reads a code from in, exchanges it and returns. Running it again with a scanner that is set up
// changes nothing, so the command from the console can be repeated.
func Enroll(ctx context.Context, cfg Config, in io.Reader, out io.Writer) error {
	if cfg.APIKey != "" {
		return errors.New("this scanner has its key from OPENLOG_SCANNER_API_KEY, which wins. Remove that variable first to use a code")
	}
	old, err := loadCredentials(cfg.StateDir)
	if err != nil {
		fmt.Fprintln(out, err) // a new key replaces it
	}
	if old != nil && old.APIURL == cfg.APIURL {
		_, err := retry(ctx, func() (*RemoteConfig, error) { return NewClient(cfg.APIURL, old.APIKey).Config(ctx) })
		if err == nil {
			fmt.Fprintf(out, "This scanner is already set up as %q in the organization %q. Nothing was changed and the code was not used.\n"+
				"To connect it to another organization, remove it in the console first and run the command again.\n", old.Instance, old.Organization)
			return nil
		}
		if !unauthorized(err) {
			return errors.New(explain(err, cfg.APIURL))
		}
	}
	code := cfg.EnrollCode
	if code == "" {
		b, err := io.ReadAll(io.LimitReader(in, 1000))
		if err != nil {
			return err
		}
		code = strings.TrimSpace(string(b))
	}
	if code == "" {
		return errors.New("no code was given; " + newCode)
	}
	c, err := retry(ctx, func() (*credentials, error) { return enroll(ctx, cfg, code) })
	if err != nil {
		return errors.New(explain(err, cfg.APIURL))
	}
	fmt.Fprintf(out, "The scanner %q is set up in the organization %q.\n", c.Instance, c.Organization)
	return nil
}

// retry tries for half a minute: openlog may be starting.
func retry[T any](ctx context.Context, do func() (T, error)) (T, error) {
	for wait := time.Second; ; wait *= 2 {
		v, err := do()
		var se *statusError
		if err == nil || wait > 16*time.Second || (errors.As(err, &se) && se.status < 500 && se.status != http.StatusTooManyRequests) {
			return v, err
		}
		select {
		case <-ctx.Done():
			return v, err
		case <-time.After(wait):
		}
	}
}

// identity decides which key the running scanner uses.
type identity struct {
	cfg     Config
	log     *slog.Logger
	refused map[string]bool // keys and codes that openlog turned down
	said    string
	saidAt  time.Time
}

// say writes a message that asks for somebody's help: when it is new, and then once an hour.
func (x *identity) say(msg string) {
	if msg == x.said && time.Since(x.saidAt) < time.Hour {
		return
	}
	x.said, x.saidAt = msg, time.Now()
	x.log.Error(msg)
}

// credentials returns what to use now; nil when there is nothing that could work, without having asked openlog in vain. The file is read
// every time: somebody may have run the command of a new code beside this process.
func (x *identity) credentials(ctx context.Context) *credentials {
	if x.cfg.APIKey != "" {
		if x.refused[x.cfg.APIKey] {
			x.say(oldKey)
			return nil
		}
		return &credentials{APIURL: x.cfg.APIURL, APIKey: x.cfg.APIKey, Instance: x.cfg.Instance}
	}
	c, err := loadCredentials(x.cfg.StateDir)
	problem := setUp
	switch {
	case err != nil:
		problem = err.Error()
	case c == nil:
	case c.APIURL != x.cfg.APIURL:
		problem = fmt.Sprintf(moved, c.APIURL, x.cfg.APIURL, newCode)
	case x.refused[c.APIKey]:
		problem = oldOwner
	default:
		return c
	}
	if code := x.cfg.EnrollCode; code != "" && !x.refused[code] {
		c, err := enroll(ctx, x.cfg, code)
		if err == nil {
			x.log.Info("scanner set up", "instance", c.Instance, "organization", c.Organization)
			return c
		}
		if ctx.Err() != nil {
			return nil
		}
		problem = explain(err, x.cfg.APIURL)
		if lasting(err) {
			x.refused[code] = true
		}
	} else if code != "" && c == nil {
		problem = "the code in OPENLOG_SCANNER_ENROLL_CODE cannot be used any more; " + newCode
	}
	x.say(problem)
	return nil
}
