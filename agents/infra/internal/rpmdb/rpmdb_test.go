package rpmdb

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

// testdata/rpmdb.sqlite was generated with Python's sqlite3 module: a
// Packages table in WAL mode (page size 4096) with synthetic rpm headers,
// several of them larger than a page (overflow chains). The last insert
// ("redis") exists only in rpmdb.sqlite-wal.
func TestReadSQLiteWithWAL(t *testing.T) {
	pkgs, err := ReadSQLite("testdata/rpmdb.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) != 64 {
		t.Fatalf("packages = %d, want 64 (gpg-pubkey skipped)", len(pkgs))
	}
	want := []Package{
		{Name: "bash", Version: "5.1.8-9.el9", Arch: "x86_64"},
		{Name: "openssl", Version: "1:3.0.7-27.el9", Arch: "x86_64"},
		{Name: "kernel-core", Version: "5.14.0-427.13.1.el9_4", Arch: "x86_64"},
	}
	if !reflect.DeepEqual(pkgs[:3], want) {
		t.Errorf("first packages = %+v", pkgs[:3])
	}
	if last := pkgs[len(pkgs)-1]; last != (Package{Name: "redis", Version: "6.2.7-1.el9", Arch: "aarch64"}) {
		t.Errorf("WAL package = %+v", last)
	}

	// Without the WAL file the uncheckpointed transaction is invisible.
	dir := t.TempDir()
	b, _ := os.ReadFile("testdata/rpmdb.sqlite")
	if err := os.WriteFile(filepath.Join(dir, "rpmdb.sqlite"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs, err = ReadSQLite(filepath.Join(dir, "rpmdb.sqlite"))
	if err != nil || len(pkgs) != 63 {
		t.Errorf("without wal: %d %v", len(pkgs), err)
	}
}

func TestCorruptInput(t *testing.T) {
	if _, err := parseSQLite([]byte("not a database"), nil); err == nil {
		t.Error("expected error")
	}
	b, _ := os.ReadFile("testdata/rpmdb.sqlite")
	broken := append([]byte(nil), b[:4096*2]...) // truncated file
	db, err := parseSQLite(broken, nil)
	if err == nil {
		if _, err = readPackages(db); err == nil {
			t.Error("truncated database must fail, not loop or panic")
		}
	}
	if _, err := ParseHeader([]byte{0, 0, 0, 9, 0, 0, 0, 1}); err == nil {
		t.Error("bad header sizes")
	}
}

func TestParseHeaderI18N(t *testing.T) {
	// NAME as I18NSTRING, no release, epoch 0 is not printed.
	store := []byte("curl\x00" + "7.76.1\x00\x00\x00\x00\x00\x00\x00\x00")
	idx := func(tag, typ, off uint32) []byte {
		e := make([]byte, 16)
		binary.BigEndian.PutUint32(e[0:], tag)
		binary.BigEndian.PutUint32(e[4:], typ)
		binary.BigEndian.PutUint32(e[8:], off)
		binary.BigEndian.PutUint32(e[12:], 1)
		return e
	}
	blob := binary.BigEndian.AppendUint32(nil, 3)
	blob = binary.BigEndian.AppendUint32(blob, uint32(len(store)))
	blob = append(blob, idx(tagName, typeI18NString, 0)...)
	blob = append(blob, idx(tagVersion, typeString, 5)...)
	blob = append(blob, idx(tagEpoch, typeInt32, 16)...)
	blob = append(blob, store...)
	p, err := ParseHeader(blob)
	if err != nil || p != (Package{Name: "curl", Version: "7.76.1"}) {
		t.Errorf("header = %+v %v", p, err)
	}
}

func TestParseQueryOutput(t *testing.T) {
	out := "bash\t5.1.8-9.el9\tx86_64\ngpg-pubkey\t8483c65d-5ccc5b19\t(none)\nopenssl\t1:3.0.7-27.el9\tx86_64\nbroken line\n"
	got := ParseQueryOutput([]byte(out))
	want := []Package{{Name: "bash", Version: "5.1.8-9.el9", Arch: "x86_64"}, {Name: "openssl", Version: "1:3.0.7-27.el9", Arch: "x86_64"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestParseSourceRPM(t *testing.T) {
	for file, want := range map[string][2]string{
		"openssl-3.0.7-27.el9.src.rpm":                {"openssl", "3.0.7-27.el9"},
		"java-17-openjdk-17.0.9.0.9-2.el9.src.rpm":    {"java-17-openjdk", "17.0.9.0.9-2.el9"},
		"nodejs-18.19.1-1.module+el9.3.0+1+a.src.rpm": {"nodejs", "18.19.1-1.module+el9.3.0+1+a"},
		"vendor-tool-1.0-1.nosrc.rpm":                 {"vendor-tool", "1.0-1"},
		"(none)":                                      {"", ""},
		"":                                            {"", ""},
	} {
		if n, v := ParseSourceRPM(file); n != want[0] || v != want[1] {
			t.Errorf("%s = %q %q", file, n, v)
		}
	}
}

func TestParseQueryOutputWithSource(t *testing.T) {
	out := "openssl-libs\t1:3.0.7-27.el9\tx86_64\topenssl-3.0.7-27.el9.src.rpm\t(none)\n" +
		"nodejs\t1:18.19.1-1.module+el9.3.0+1+a\tx86_64\tnodejs-18.19.1-1.module+el9.3.0+1+a.src.rpm\tnodejs:18:9030020240301:rhel9\n" +
		"bash\t5.1.8-9.el9\tx86_64\tbash-5.1.8-9.el9.src.rpm\n"
	want := []Package{
		{Name: "openssl-libs", Version: "1:3.0.7-27.el9", Arch: "x86_64", SourceName: "openssl", SourceVersion: "3.0.7-27.el9"},
		{Name: "nodejs", Version: "1:18.19.1-1.module+el9.3.0+1+a", Arch: "x86_64", SourceName: "nodejs", SourceVersion: "18.19.1-1.module+el9.3.0+1+a", Module: "nodejs:18"},
		{Name: "bash", Version: "5.1.8-9.el9", Arch: "x86_64", SourceName: "bash", SourceVersion: "5.1.8-9.el9"},
	}
	if got := ParseQueryOutput([]byte(out)); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}

// SUSE's rpm has no modules: it prints an error per package, nothing else, and exits with 0.
func TestReadCLIWithoutModules(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell")
	}
	fake := filepath.Join(t.TempDir(), "rpm")
	script := "#!/bin/sh\ncase \"$*\" in *MODULARITYLABEL*) echo 'error: unknown tag' >&2; exit 0;; esac\n" +
		"printf 'zlib\\t1.2.13-150500.4.3.1\\tx86_64\\tzlib-1.2.13-150500.4.3.1.src.rpm\\n'\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := ReadCLI(t.Context(), fake, "/")
	if err != nil || len(got) != 1 || got[0].SourceName != "zlib" {
		t.Errorf("%+v %v", got, err)
	}
}
