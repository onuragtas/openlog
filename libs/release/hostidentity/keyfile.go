package hostidentity

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"time"
)

// Subdir is the directory of the key files below an agent's state directory.
const Subdir = "identity"

// maxKeyFile bounds what is read from a key file.
const maxKeyFile = 4096

// ErrNoKey is returned by Load when the host has no key yet.
var ErrNoKey = errors.New("hostidentity: no key for this host")

// errCorrupt marks a key file that exists but holds no usable key.
var errCorrupt = errors.New("hostidentity: unusable key file")

// Key is the private identity of one host. It prints as its fingerprint, whatever formats it.
type Key struct {
	hostID  string
	private ed25519.PrivateKey
}

// HostID is the host.id the key was created for.
func (k *Key) HostID() string { return k.hostID }

// PublicKey returns the public half.
func (k *Key) PublicKey() ed25519.PublicKey { return k.private.Public().(ed25519.PublicKey) }

// Fingerprint identifies the key (see the package function).
func (k *Key) Fingerprint() string { return Fingerprint(k.PublicKey()) }

// Format, String, LogValue and MarshalJSON keep the private key out of logs and dumps, including %#v and %x.
func (k *Key) Format(f fmt.State, _ rune)   { _, _ = io.WriteString(f, k.String()) }
func (k *Key) String() string               { return "host key " + k.Fingerprint() }
func (k *Key) LogValue() slog.Value         { return slog.StringValue(k.Fingerprint()) }
func (k *Key) MarshalJSON() ([]byte, error) { return json.Marshal(k.Fingerprint()) }

// NewKey generates a key for hostID without storing it.
func NewKey(hostID string) (*Key, error) {
	if !ValidHostID(hostID) {
		return nil, errors.New("hostidentity: invalid host id")
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &Key{hostID: hostID, private: priv}, nil
}

// keyFile is the stored form.
type keyFile struct {
	Version   int    `json:"version"`
	HostID    string `json:"host_id"`
	Seed      []byte `json:"private_key"` // base64 of the 32-byte Ed25519 seed
	CreatedAt string `json:"created_at"`
}

// Path returns the key file of hostID in dir. The name depends on the host id: a machine cloned from an image and given
// its own machine id finds no key under its new id and creates one, instead of carrying the image's key into its new
// identity.
func Path(dir, hostID string) string {
	sum := sha256.Sum256([]byte(hostID))
	return filepath.Join(dir, hex.EncodeToString(sum[:8])+".key")
}

// Load reads the key of hostID. A component that runs next to the infra agent and must sign as the same host uses this,
// not LoadOrCreate: a host has one key.
func Load(dir, hostID string) (*Key, error) {
	if !ValidHostID(hostID) {
		return nil, errors.New("hostidentity: invalid host id")
	}
	path := Path(dir, hostID)
	fi, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoKey
	}
	if err != nil {
		return nil, fmt.Errorf("hostidentity: %w", err)
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("hostidentity: %s is not a regular file", path)
	}
	if fi.Size() > maxKeyFile {
		return nil, errCorrupt
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("hostidentity: %w", err)
	}
	var f keyFile
	// The error never quotes the file: it holds the private key.
	if err := json.Unmarshal(b, &f); err != nil || f.Version != 1 || len(f.Seed) != ed25519.SeedSize || f.HostID != hostID {
		return nil, errCorrupt
	}
	return &Key{hostID: hostID, private: ed25519.NewKeyFromSeed(f.Seed)}, nil
}

// LoadOrCreate returns the key of hostID, creating it on the first start of a host. created reports a new key.
//
// An unreadable directory or a failing disk is an error and never a new key: a key that is not stored would bind the
// host to something the next start no longer has. A file that is there but damaged is renamed to *.corrupt and
// replaced; the lost key cannot come back, and the backend will ask an administrator to approve the new one.
func LoadOrCreate(dir, hostID string) (key *Key, created bool, err error) {
	path := Path(dir, hostID)
	key, err = Load(dir, hostID)
	switch {
	case err == nil:
		return key, false, tighten(path)
	case errors.Is(err, errCorrupt):
		if err := os.Rename(path, path+".corrupt"); err != nil {
			return nil, false, fmt.Errorf("hostidentity: %w", err)
		}
	case !errors.Is(err, ErrNoKey):
		return nil, false, err
	}
	if key, err = NewKey(hostID); err != nil {
		return nil, false, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, false, fmt.Errorf("hostidentity: %w", err)
	}
	won, err := store(path, key)
	if err != nil {
		return nil, false, fmt.Errorf("hostidentity: %w", err)
	}
	if !won { // another process created it between Load and here
		key, err = Load(dir, hostID)
		return key, false, err
	}
	return key, true, nil
}

// tighten removes access that anybody but the owner has gained to an existing key file (a restore, a copied directory).
func tighten(path string) error {
	fi, err := os.Lstat(path)
	if err != nil || runtime.GOOS == "windows" || fi.Mode().Perm()&0o077 == 0 {
		return nil // Windows: the state directory's ACL applies, mode bits do not exist
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("hostidentity: key file is readable by other users: %w", err)
	}
	return nil
}

// store writes the key durably under a name that must not exist yet: a complete file appears at once or not at all, and
// of two processes exactly one wins.
func store(path string, k *Key) (won bool, err error) {
	b, err := json.Marshal(keyFile{Version: 1, HostID: k.hostID, Seed: k.private.Seed(),
		CreatedAt: time.Now().UTC().Format(time.RFC3339)})
	if err != nil {
		return false, err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".new-*") // mode 0600
	if err != nil {
		return false, err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, bytes.NewReader(b))
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return false, err
	}
	if err := os.Link(tmp.Name(), path); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return false, nil
		}
		// A file system without hard links: rename is still atomic, and two agents starting at once on one is not a
		// case that exists.
		if _, serr := os.Lstat(path); serr == nil {
			return false, nil
		}
		if err := os.Rename(tmp.Name(), path); err != nil {
			return false, err
		}
	}
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		d.Close()
	}
	return true, nil
}

// List returns the usable keys in dir, oldest file first. A machine has more than one only after its host id changed.
func List(dir string) ([]*Key, error) {
	ents, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("hostidentity: %w", err)
	}
	type dated struct {
		key *Key
		at  time.Time
	}
	var found []dated
	for _, e := range ents {
		if filepath.Ext(e.Name()) != ".key" || !e.Type().IsRegular() {
			continue
		}
		fi, err := e.Info()
		if err != nil || fi.Size() > maxKeyFile {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("hostidentity: %w", err)
		}
		var f keyFile
		if json.Unmarshal(b, &f) != nil || filepath.Base(Path(dir, f.HostID)) != e.Name() {
			continue
		}
		if k, err := Load(dir, f.HostID); err == nil {
			found = append(found, dated{k, fi.ModTime()})
		}
	}
	slices.SortFunc(found, func(a, b dated) int { return a.at.Compare(b.at) })
	out := make([]*Key, len(found))
	for i, d := range found {
		out[i] = d.key
	}
	return out, nil
}
