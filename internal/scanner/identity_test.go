package scanner

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	goodCode  = "ole_good"
	givenKey  = "ola_given"
	tokenText = "github_pat_secret"
)

// setupServer is openlog as a scanner that is being set up sees it.
type setupServer struct {
	*httptest.Server
	mu      sync.Mutex
	used    bool
	revoked bool
	asked   map[string]int
	tokens  bool
	claims  []Claim
}

func newSetupServer(t *testing.T) *setupServer {
	s := &setupServer{asked: map[string]int{}}
	refuse := func(w http.ResponseWriter, status int, code, message string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": message}})
	}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		path := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		s.asked[path]++
		if path == "enroll" {
			var in map[string]string
			_ = json.NewDecoder(r.Body).Decode(&in)
			if in["code"] != goodCode || s.used {
				refuse(w, 409, "failed_precondition", "this code was already used")
				return
			}
			s.used, s.revoked = true, false
			_ = json.NewEncoder(w).Encode(map[string]string{"api_key": givenKey, "instance": "web-2", "organization": "Acme"})
			return
		}
		if s.revoked || r.Header.Get("Authorization") != "Bearer "+givenKey {
			refuse(w, 401, "unauthenticated", "invalid API key")
			return
		}
		switch path {
		case "claim":
			var c Claim
			_ = json.NewDecoder(r.Body).Decode(&c)
			s.claims = append(s.claims, c)
			_ = json.NewEncoder(w).Encode(map[string]any{"job": nil, "reason": "nothing is due", "config_revision": "7"})
		case "config":
			gh := map[string]string{"api_url": "https://api.github.com"}
			if s.tokens {
				gh["token"] = tokenText
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"revision": "7", "organization": "Acme", "nuclei_rate": 55, "ct_url": "off", "github": gh})
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *setupServer) count(path string) int { s.mu.Lock(); defer s.mu.Unlock(); return s.asked[path] }

func setupConfig(t *testing.T, s *setupServer, kv ...string) Config {
	t.Helper()
	m := map[string]string{"OPENLOG_SCANNER_API_URL": s.URL, "OPENLOG_SCANNER_STATE_DIR": filepath.Join(t.TempDir(), "state"), "OPENLOG_SCANNER_INSTANCE": "web",
		"OPENLOG_SCANNER_ALIVE_FILE": filepath.Join(t.TempDir(), "alive"), "OPENLOG_SCANNER_PRESSURE_REQUIRED": "false"}
	for i := 0; i < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	cfg, err := LoadConfig(func(k string) string { return m[k] })
	if err != nil {
		t.Fatal(err)
	}
	cfg.PollInterval = 5 * time.Millisecond
	return cfg
}

type safeBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}
func (b *safeBuffer) String() string { b.mu.Lock(); defer b.mu.Unlock(); return b.b.String() }

// start runs a scanner until the test ends and returns its log.
func start(t *testing.T, cfg Config) *safeBuffer {
	t.Helper()
	log := &safeBuffer{}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	r := NewRunner(cfg, slog.New(slog.NewTextHandler(log, nil)))
	go func() { defer close(done); _ = r.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done; hiddenDir = "" })
	return log
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 1000 {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal(what)
}

func TestACodeIsExchangedOnceAndTheKeyIsKeptForItsOwner(t *testing.T) {
	s := newSetupServer(t)
	cfg := setupConfig(t, s)
	var out bytes.Buffer
	if err := Enroll(t.Context(), cfg, strings.NewReader(goodCode+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(filepath.Join(cfg.StateDir, credentialsFile))
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("%v %v", st, err)
	}
	if dir, err := os.Stat(cfg.StateDir); err != nil || dir.Mode().Perm() != 0o700 {
		t.Fatalf("%v %v", dir, err)
	}
	// The same command again: nothing is used up and nothing fails.
	if err := Enroll(t.Context(), cfg, strings.NewReader(goodCode), &out); err != nil || s.count("enroll") != 1 {
		t.Fatalf("%v, %d exchanges", err, s.count("enroll"))
	}
	if strings.Contains(out.String(), givenKey) || !strings.Contains(out.String(), `"web-2" is set up in the organization "Acme"`) || !strings.Contains(out.String(), "already set up") {
		t.Fatal(out.String())
	}
	log := start(t, cfg)
	eventually(t, "no claim", func() bool { return s.count("claim") > 1 })
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.claims[0].Instance != "web-2" || strings.Contains(log.String(), givenKey) {
		t.Fatalf("%+v %s", s.claims[0], log)
	}
}

func TestACodeThatCannotBeUsedSaysWhatToDo(t *testing.T) {
	s := newSetupServer(t)
	s.used = true
	cfg := setupConfig(t, s)
	if err := Enroll(t.Context(), cfg, strings.NewReader(goodCode), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "already used") {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(cfg.StateDir); len(entries) != 0 {
		t.Fatalf("left behind: %v", entries)
	}
	if err := Enroll(t.Context(), cfg, strings.NewReader(""), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "create a new code") {
		t.Fatal(err)
	}
	if err := Enroll(t.Context(), setupConfig(t, s, "OPENLOG_SCANNER_API_KEY", "ola_x"), strings.NewReader(goodCode), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "wins") {
		t.Fatal(err)
	}
	// In the environment of a container that is created again after its volume was lost: asked once, not every minute.
	log := start(t, setupConfig(t, s, "OPENLOG_SCANNER_ENROLL_CODE", goodCode))
	before := s.count("enroll")
	eventually(t, "no message", func() bool { return strings.Contains(log.String(), "already used") })
	time.Sleep(50 * time.Millisecond)
	if n := s.count("enroll"); n > before+1 || s.count("claim") != 0 {
		t.Fatalf("%d exchanges, %d claims", n, s.count("claim"))
	}
}

func TestACodeIsNotUsedUpWhenTheKeyCannotBeKept(t *testing.T) {
	s := newSetupServer(t)
	cfg := setupConfig(t, s)
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.StateDir = filepath.Join(file, "state")
	if err := Enroll(t.Context(), cfg, strings.NewReader(goodCode), &bytes.Buffer{}); err == nil || s.count("enroll") != 0 {
		t.Fatalf("%v, %d exchanges", err, s.count("enroll"))
	}
}

func TestARevokedScannerSaysSoAndStopsAsking(t *testing.T) {
	for name, kv := range map[string][]string{"with a code": nil, "with a key from the environment": {"OPENLOG_SCANNER_API_KEY", givenKey}} {
		t.Run(name, func(t *testing.T) {
			s := newSetupServer(t)
			cfg := setupConfig(t, s, kv...)
			if kv == nil {
				if err := Enroll(t.Context(), cfg, strings.NewReader(goodCode), &bytes.Buffer{}); err != nil {
					t.Fatal(err)
				}
			}
			log := start(t, cfg)
			eventually(t, "no claim", func() bool { return s.count("claim") > 0 })
			s.mu.Lock()
			s.revoked = true
			s.mu.Unlock()
			eventually(t, "no message", func() bool { return strings.Contains(log.String(), "will not ask again") })
			n := s.count("claim")
			time.Sleep(50 * time.Millisecond)
			if s.count("claim") != n || strings.Count(log.String(), "will not ask again") != 1 {
				t.Fatalf("%d claims after %d: %s", s.count("claim"), n, log)
			}
			if kv != nil {
				return
			}
			// A new code beside the running scanner brings it back.
			s.mu.Lock()
			s.used = false
			s.mu.Unlock()
			cfg2 := cfg
			if err := Enroll(t.Context(), cfg2, strings.NewReader(goodCode), &bytes.Buffer{}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAKeyStaysWithTheAddressItCameFrom(t *testing.T) {
	s, other := newSetupServer(t), newSetupServer(t)
	cfg := setupConfig(t, s)
	if err := Enroll(t.Context(), cfg, strings.NewReader(goodCode), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	cfg.APIURL = other.URL
	log := start(t, cfg)
	eventually(t, "no message", func() bool { return strings.Contains(log.String(), "is not sent to") })
	if other.count("claim") != 0 {
		t.Fatal("the key was sent")
	}
}

func TestSettingsFromTheConsole(t *testing.T) {
	remote := &RemoteConfig{NucleiRate: 55, CTURL: "off"}
	remote.GitHub.APIURL, remote.GitHub.Token = "https://api.github.com", tokenText
	s := newSetupServer(t)
	paths := []string{"OPENLOG_SCANNER_NUCLEI_PATH", "/bin/true"}
	cfg := setupConfig(t, s, paths...)
	e := newEngines(cfg, remote)
	if e["nuclei"].(*Nuclei).Rate != 55 || e["domain"].(*Domain).ctURL != "" || e["github"].(*GitHub).token != tokenText {
		t.Fatalf("%+v", e)
	}
	// Before openlog has answered, and after it took the token away.
	remote.GitHub.Token = ""
	if newEngines(cfg, nil)["github"] != nil || newEngines(cfg, remote)["github"] != nil {
		t.Fatal("an engine without a token")
	}
	remote.GitHub.Token = tokenText
	// The environment wins, and says so without saying the secret.
	cfg = setupConfig(t, s, append(paths, "OPENLOG_SCANNER_NUCLEI_RATE", "10", "OPENLOG_SCANNER_CT_URL", "https://ct.example.com", "OPENLOG_SCANNER_GITHUB_TOKEN", "own", "OPENLOG_SCANNER_SCANS", "nuclei,github,domain")...)
	e = newEngines(cfg, remote)
	if e["nuclei"].(*Nuclei).Rate != 10 || e["domain"].(*Domain).ctURL != "https://ct.example.com" || e["github"].(*GitHub).token != "own" {
		t.Fatalf("%+v", e)
	}
	if v, ok := cfg.Environment["github_token"]; !ok || v != "" || cfg.Environment["nuclei_rate"] != "10" || cfg.Environment["scans"] == "" {
		t.Fatalf("%v", cfg.Environment)
	}
	// Another address in this container does not get the console's token.
	cfg = setupConfig(t, s, "OPENLOG_SCANNER_GITHUB_API_URL", "https://github.example.com/api/v3")
	if st := newEngines(cfg, remote)["github"].Status(t.Context()); st.Ready || !strings.Contains(st.Error, "not sent there") {
		t.Fatalf("%+v", st)
	}
	remote.GitHub.Token, remote.GitHub.Withheld = "", "not_enrolled"
	if st := newEngines(setupConfig(t, s), remote)["github"].Status(t.Context()); st.Ready || !strings.Contains(st.Error, "set up with a code") {
		t.Fatalf("%+v", st)
	}
}

func TestTheTokenReachesTheEnginesButNotTheLog(t *testing.T) {
	s := newSetupServer(t)
	s.tokens = true
	cfg := setupConfig(t, s, "OPENLOG_SCANNER_ENROLL_CODE", goodCode, "OPENLOG_SCANNER_SCANS", "domain,nuclei", "OPENLOG_SCANNER_NUCLEI_PATH", "/bin/true")
	log := start(t, cfg)
	eventually(t, "no claim after the settings", func() bool { return s.count("claim") > 2 })
	if s.count("config") != 1 || !strings.Contains(log.String(), "settings from the console taken over") {
		t.Fatalf("%d, %s", s.count("config"), log)
	}
	for _, secret := range []string{tokenText, givenKey, goodCode} {
		if strings.Contains(log.String(), secret) {
			t.Errorf("%s is in the log", secret)
		}
	}
}
