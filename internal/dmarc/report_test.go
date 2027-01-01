package dmarc

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"
)

const sample = `<?xml version="1.0" encoding="UTF-8" ?>
<feedback xmlns="urn:ietf:params:xml:ns:dmarc-2.0">
  <report_metadata>
    <org_name>Receiver Inc.</org_name><email>noreply@receiver.example</email><report_id>42.1</report_id>
    <date_range><begin>1798675200</begin><end>1798761599</end></date_range>
  </report_metadata>
  <policy_published><domain>Example.com</domain><adkim>r</adkim><p>quarantine</p><sp>none</sp><pct>50</pct></policy_published>
  <record><row><source_ip>192.0.2.10</source_ip><count>7</count><policy_evaluated><disposition>none</disposition><dkim>pass</dkim><spf>fail</spf></policy_evaluated></row>
    <identifiers><header_from>example.com</header_from></identifiers><auth_results><dkim><domain>example.com</domain><result>pass</result></dkim></auth_results></record>
  <record><row><source_ip>192.0.2.10</source_ip><count>3</count><policy_evaluated><disposition>none</disposition><dkim>pass</dkim><spf>fail</spf></policy_evaluated></row></record>
  <record><row><source_ip>::ffff:198.51.100.7</source_ip><count>5</count><policy_evaluated><disposition>quarantine</disposition><dkim>fail</dkim><spf>fail</spf></policy_evaluated></row></record>
  <record><row><source_ip>nonsense</source_ip><count>5</count></row></record>
  <record><row><source_ip>192.0.2.11</source_ip><count>-5</count></row></record>
</feedback>`

func zipped(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for name, body := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.Write([]byte(body))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func gzipped(body string) []byte {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	_, _ = w.Write([]byte(body))
	_ = w.Close()
	return b.Bytes()
}

func check(t *testing.T, name string, got []*Report, err error) {
	t.Helper()
	if err != nil || len(got) != 1 {
		t.Fatalf("%s: %d reports, %v", name, len(got), err)
	}
	r := got[0]
	if r.Domain != "example.com" || r.Reporter != "Receiver Inc." || r.ID != "42.1" || r.Policy != "quarantine" || r.SubPolicy != "none" || r.Percent != 50 ||
		r.End.Sub(r.Begin).Hours() < 23 {
		t.Errorf("%s: %+v", name, r)
	}
	want := []Source{{Address: "192.0.2.10", Count: 10, DKIM: true, Disposition: "none"}, {Address: "198.51.100.7", Count: 5, Disposition: "quarantine"}}
	if fmt.Sprint(r.Sources) != fmt.Sprint(want) {
		t.Errorf("%s: %+v", name, r.Sources)
	}
}

func TestParse(t *testing.T) {
	for name, data := range map[string][]byte{"xml": []byte(sample), "xml with a mark": []byte("\xef\xbb\xbf\r\n" + sample), "gzip": gzipped(sample),
		"zip": zipped(t, map[string]string{"receiver!example.com.xml": sample, "readme.txt": "hello"})} {
		got, err := Parse(data)
		check(t, name, got, err)
	}
}

func TestParseRefuses(t *testing.T) {
	bomb := strings.Repeat(" ", 30<<20)
	many := strings.Repeat(`<record><row><source_ip>192.0.2.1</source_ip><count>1</count></row></record>`, maxRecords+1)
	for name, c := range map[string]struct {
		data []byte
		want string
	}{
		"empty":             {nil, "no DMARC"},
		"text":              {[]byte("hello"), "no DMARC"},
		"other xml":         {[]byte("<html></html>"), "no DMARC"},
		"gzip bomb":         {gzipped("<feedback>" + bomb + "</feedback>"), "too large"},
		"zip bomb":          {zipped(t, map[string]string{"a.xml": "<feedback>" + bomb + "</feedback>"}), "too large"},
		"many files":        {zipped(t, map[string]string{"1.xml": sample, "2.xml": sample, "3.xml": sample, "4.xml": sample, "5.xml": sample, "6.xml": sample, "7.xml": sample, "8.xml": sample, "9.xml": sample, "10.xml": sample, "11.xml": sample}), "more than 10"},
		"too many records":  {[]byte(strings.Replace(sample, "</feedback>", many+"</feedback>", 1)), "too large"},
		"entities":          {[]byte(`<!DOCTYPE x [<!ENTITY a "aaaa">]>` + strings.TrimPrefix(sample, `<?xml version="1.0" encoding="UTF-8" ?>`)), "document type"},
		"external entity":   {[]byte(`<!DOCTYPE feedback SYSTEM "http://192.0.2.1/x.dtd">` + strings.TrimPrefix(sample, `<?xml version="1.0" encoding="UTF-8" ?>`)), "document type"},
		"cut off":           {[]byte(sample[:len(sample)-200]), "not valid XML"},
		"no domain":         {[]byte(strings.Replace(sample, "<domain>Example.com</domain>", "<domain>../../etc</domain>", 1)), "no valid domain"},
		"a year":            {[]byte(strings.Replace(sample, "<begin>1798675200", "<begin>1767139200", 1)), "time range"},
		"backwards":         {[]byte(strings.Replace(sample, "<end>1798761599", "<end>1", 1)), "time range"},
		"broken gzip":       {gzipped(sample)[:60], "unpacking"},
		"more than allowed": {make([]byte, MaxFile+1), "too large"},
	} {
		if got, err := Parse(c.data); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v %v", name, got, err)
		}
	}
}

func TestParseMail(t *testing.T) {
	b64 := func(b []byte) string {
		s, out := base64.StdEncoding.EncodeToString(b), ""
		for len(s) > 76 {
			out, s = out+s[:76]+"\r\n ", s[76:] // some senders indent
		}
		return out + s
	}
	attached := func(typ, name string, data []byte) string {
		return "From: a@receiver.example\r\nSubject: Report\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=\"b\"\r\n\r\n" +
			"--b\r\nContent-Type: text/plain\r\n\r\n<feedback> is attached\r\n--b\r\nContent-Type: " + typ + "; name=\"" + name + "\"\r\nContent-Transfer-Encoding: base64\r\n\r\n" +
			b64(data) + "\r\n--b--\r\n"
	}
	for name, raw := range map[string]string{
		"zip":                attached("application/zip", "r.zip", zipped(t, map[string]string{"r.xml": sample})),
		"gzip, wrong type":   attached("application/octet-stream", "r", gzipped(sample)),
		"the whole body":     "From: a@receiver.example\r\nContent-Type: application/gzip\r\nContent-Transfer-Encoding: base64\r\n\r\n" + b64(gzipped(sample)),
		"xml, not encoded":   "From: a@receiver.example\r\nContent-Type: text/xml\r\n\r\n" + sample,
		"multipart in multi": "Content-Type: multipart/mixed; boundary=o\r\n\r\n--o\r\n" + strings.TrimPrefix(attached("application/zip", "r.zip", zipped(t, map[string]string{"r.xml": sample})), "From: a@receiver.example\r\nSubject: Report\r\nMIME-Version: 1.0\r\n") + "\r\n--o--\r\n",
	} {
		got, err := ParseMail([]byte(raw))
		check(t, name, got, err)
	}
	for name, raw := range map[string]string{"not an e-mail": "\x00\x01", "another e-mail": "From: a@b.example\r\n\r\nHello", "no boundary": "Content-Type: multipart/mixed\r\n\r\n" + sample} {
		if _, err := ParseMail([]byte(raw)); !errors.Is(err, ErrNoReport) {
			t.Errorf("%s: %v", name, err)
		}
	}
	deep := ""
	for i := range 50 {
		deep += fmt.Sprintf("Content-Type: multipart/mixed; boundary=b%d\r\n\r\n--b%d\r\n", i, i)
	}
	if _, err := ParseMail([]byte(deep + sample)); !errors.Is(err, ErrNoReport) {
		t.Errorf("deep: %v", err)
	}
	if _, err := ParseMail([]byte(attached("application/gzip", "r.gz", gzipped("<feedback>"+strings.Repeat(" ", 30<<20))))); err == nil || errors.Is(err, ErrNoReport) {
		t.Errorf("a bomb: %v", err)
	}
}

func FuzzParse(f *testing.F) {
	f.Add([]byte(sample))
	f.Add(gzipped(sample))
	f.Fuzz(func(_ *testing.T, b []byte) {
		_, _ = Parse(b)
		_, _ = ParseMail(b)
	})
}
