package backup

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"filippo.io/age"
)

// Encryption (D-188). The files are ordinary age files (https://age-encryption.org/v1), so that they can be opened without openlog. The
// server knows the public key only: it can write backups and not read them. The private key is the owner's, and is never stored here.

const (
	// encryptedSuffix is added to the name of an encrypted dump.
	encryptedSuffix = ".age"
	// filesSuffix replaces ".dump" in the name of the second file of an encrypted backup: what a server needs besides its database.
	filesSuffix = ".files.age"
	// maxExtraFile is the most of .env that is taken along; it has a few kilobytes.
	maxExtraFile = 1 << 20
)

// Manifest is manifest.json in the second file: what the dump holds.
type Manifest struct {
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	Dump      string    `json:"dump"`
	// DumpBytes is the size of the dump before encryption.
	DumpBytes int64 `json:"dump_bytes"`
	// Tables are the rows of each table in the snapshot the dump was made from; absent when they could not be counted.
	Tables map[string]int64 `json:"tables,omitempty"`
}

func recipientsOf(keys []string) ([]age.Recipient, error) {
	out := make([]age.Recipient, 0, len(keys)+1)
	for _, k := range keys {
		r, err := age.ParseX25519Recipient(k)
		if err != nil {
			return nil, errors.New("the public key of the backups is not valid: no backup is written unencrypted instead")
		}
		out = append(out, r)
	}
	return out, nil
}

// NewKey makes a key pair. Nothing keeps the private one.
func NewKey() (private, public string, err error) {
	id, err := age.GenerateX25519Identity()
	if err != nil {
		return "", "", err
	}
	return id.String(), id.Recipient().String(), nil
}

// KeyFile is the text of a key file, in the format of age-keygen.
func KeyFile(private, public string, now time.Time) string {
	return fmt.Sprintf("# openlog backup key, created %s\n# public key: %s\n%s\n", now.UTC().Format(time.RFC3339), public, private)
}

// Decrypt writes the content of an encrypted file to w. key is the text of the key file. Everything is authenticated, but only at the end:
// what was written before an error must not be used.
func Decrypt(key io.Reader, src io.Reader, w io.Writer) error {
	ids, err := age.ParseIdentities(key)
	if err != nil {
		return fmt.Errorf("the key file cannot be read (it has a line that begins with AGE-SECRET-KEY-): %w", err)
	}
	r, err := age.Decrypt(src, ids...)
	if err != nil {
		var wrong *age.NoIdentityMatchError
		if errors.As(err, &wrong) {
			return errors.New("the file was encrypted for another key")
		}
		return err
	}
	if _, err := io.Copy(w, r); err != nil {
		return fmt.Errorf("the file is damaged or incomplete: %w", err)
	}
	return nil
}

// Encrypt writes content to w, encrypted for the public keys.
func Encrypt(w io.Writer, keys []string, content []byte) error {
	rs, err := recipientsOf(keys)
	if err != nil {
		return err
	}
	enc, err := age.Encrypt(w, rs...)
	if err != nil {
		return err
	}
	if _, err := enc.Write(content); err != nil {
		return err
	}
	return enc.Close()
}

// dumpWriter counts what pg_dump writes and keeps its first bytes, which say whether it is an archive.
type dumpWriter struct {
	w    io.Writer
	head []byte
	n    int64
}

func (d *dumpWriter) Write(p []byte) (int, error) {
	if room := 5 - len(d.head); room > 0 {
		d.head = append(d.head, p[:min(room, len(p))]...)
	}
	n, err := d.w.Write(p)
	d.n += int64(n)
	return n, err
}

// check refuses what is no pg_dump archive.
func (d *dumpWriter) check() error {
	if string(d.head) != "PGDMP" {
		return fmt.Errorf("pg_dump wrote no archive (%d bytes)", d.n)
	}
	return nil
}

// writeFile writes a private file under its final name only once it is complete. With recipients it is encrypted.
func writeFile(path string, recipients []age.Recipient, fill func(w io.Writer) error) (size int64, err error) {
	tmp := path + ".partial"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp)
		}
	}()
	var w io.Writer = f
	var enc io.WriteCloser
	if len(recipients) > 0 {
		if enc, err = age.Encrypt(f, recipients...); err != nil {
			_ = f.Close()
			return 0, err
		}
		w = enc
	}
	err = fill(w)
	if enc != nil && err == nil { // the last chunk; without it the file counts as cut off
		err = enc.Close()
	}
	if serr := f.Sync(); err == nil {
		err = serr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return 0, err
	}
	fi, err := os.Stat(tmp)
	if err != nil {
		return 0, err
	}
	return fi.Size(), os.Rename(tmp, path)
}

// WriteDump writes a dump to path, encrypted when there are keys. It returns the sizes of the file and of the dump in it.
func WriteDump(path string, keys []string, dump func(w io.Writer) error) (size, plain int64, err error) {
	rs, err := recipientsOf(keys)
	if err != nil {
		return 0, 0, err
	}
	return writeDump(path, rs, dump)
}

func writeDump(path string, rs []age.Recipient, dump func(w io.Writer) error) (size, plain int64, err error) {
	d := &dumpWriter{}
	size, err = writeFile(path, rs, func(w io.Writer) error {
		d.w = w
		if err := dump(d); err != nil {
			return err
		}
		return d.check()
	})
	return size, d.n, err
}

// writeExtras writes the second file of an encrypted backup: .env and the manifest.
func writeExtras(path string, rs []age.Recipient, envFile string, m Manifest) (int64, error) {
	if len(rs) == 0 {
		return 0, errors.New("internal error: .env is never written unencrypted")
	}
	env, err := readLimited(envFile)
	if err != nil {
		return 0, fmt.Errorf(".env cannot be read: %w", err)
	}
	files := map[string][]byte{".env": env}
	order := []string{".env"}
	// Ignored by install-server.sh, and used by who runs docker compose themselves.
	if b, err := readLimited(filepath.Join(filepath.Dir(envFile), "docker-compose.override.yml")); err == nil {
		files["docker-compose.override.yml"] = b
		order = append(order, "docker-compose.override.yml")
	}
	if files["manifest.json"], err = json.MarshalIndent(m, "", "  "); err != nil {
		return 0, err
	}
	order = append(order, "manifest.json")
	return writeFile(path, rs, func(w io.Writer) error {
		tw := tar.NewWriter(w)
		for _, name := range order {
			if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(files[name])), ModTime: m.CreatedAt}); err != nil {
				return err
			}
			if _, err := tw.Write(files[name]); err != nil {
				return err
			}
		}
		return tw.Close()
	})
}

func readLimited(path string) ([]byte, error) {
	if path == "" {
		return nil, errors.New("its path is not known (OPENLOG_UPDATER_ENV_FILE)")
	}
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > maxExtraFile {
		return nil, fmt.Errorf("%s is not a file of less than 1 MB", filepath.Base(path))
	}
	return os.ReadFile(path)
}

const privateKeyPrefix = "AGE-SECRET-KEY-"

// privateKeyIn returns the name of a small file directly in one of the directories that holds a private key. A copy of it beside the
// backups makes their encryption worthless, and it is easily left there after a restore.
func privateKeyIn(dirs ...string) string {
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if dir == "" || err != nil {
			continue
		}
		for _, e := range entries {
			fi, err := e.Info()
			if err != nil || !fi.Mode().IsRegular() || fi.Size() > 64<<10 || strings.HasPrefix(e.Name(), filePrefix) {
				continue
			}
			if b, err := os.ReadFile(filepath.Join(dir, e.Name())); err == nil && bytes.Contains(b, []byte(privateKeyPrefix+"1")) {
				return e.Name()
			}
		}
	}
	return ""
}
