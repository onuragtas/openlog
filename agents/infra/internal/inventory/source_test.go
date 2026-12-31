package inventory

import (
	"encoding/json"
	"testing"
)

func TestSourcePackages(t *testing.T) {
	dpkg := ParseDpkgStatus([]byte(`Package: libssl3
Status: install ok installed
Architecture: amd64
Source: openssl
Version: 3.0.2-0ubuntu1.15

Package: libc6
Status: install ok installed
Architecture: amd64
Source: glibc (2.36-9)
Version: 2.36-9+b1

Package: bash
Status: install ok installed
Architecture: amd64
Version: 5.1-6ubuntu1

Package: gone
Status: deinstall ok config-files
Source: openssl
Version: 1
`))
	apk := ParseApkInstalled([]byte("P:libcrypto3\nV:3.1.4-r5\nA:x86_64\no:openssl\n\nP:musl\nV:1.2.4-r2\nA:x86_64\n"))
	want := []string{
		`{"manager":"dpkg","name":"libssl3","version":"3.0.2-0ubuntu1.15","arch":"amd64","source":"openssl"}`,
		`{"manager":"dpkg","name":"libc6","version":"2.36-9+b1","arch":"amd64","source":"glibc","source_version":"2.36-9"}`,
		`{"manager":"dpkg","name":"bash","version":"5.1-6ubuntu1","arch":"amd64","source":"bash"}`,
		`{"manager":"apk","name":"libcrypto3","version":"3.1.4-r5","arch":"x86_64","source":"openssl"}`,
		`{"manager":"apk","name":"musl","version":"1.2.4-r2","arch":"x86_64","source":"musl"}`,
	}
	got := append(dpkg, apk...)
	if len(got) != len(want) {
		t.Fatalf("%d packages: %+v", len(got), got)
	}
	for i, p := range got {
		if b, _ := json.Marshal(p); string(b) != want[i] {
			t.Errorf("got  %s\nwant %s", b, want[i])
		}
	}
}
