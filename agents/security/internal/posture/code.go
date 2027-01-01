package posture

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Limits of one run. What lies beyond is said, and then nothing counts as fixed.
const (
	maxWalked     = 300_000 // directory entries
	maxPerUpper   = 100_000 // of one container
	maxRead       = 40_000  // files looked into
	maxCodeSize   = 1 << 20 // a larger file is data
	maxNamedFiles = 10      // of one container, before they are one finding
)

// startWindow: what a container writes this soon after it was created or started is the work of its own start script.
const startWindow = 5 * time.Minute

var (
	// webCode is run by a web server when somebody asks for it.
	webCode = regexp.MustCompile(`(?i)\.(?:php[0-9]?|phtml|phar|jspx?|jspf|aspx?|ashx|asmx|cgi|war)$`)
	// otherCode has to be started by something.
	otherCode = regexp.MustCompile(`(?i)\.(?:pl|py|sh|so(?:\.[0-9]+)*|elf)$`)
	// generated are directories in which applications write code of their own: compiled templates and caches.
	generated = regexp.MustCompile(`(?i)/(?:[^/]*cache[^/]*|compiled|compile|templates_c|generated|storage/framework|node_modules|__pycache__|site-packages|dist-packages|vendor)/`)
	// unpacked are places in which libraries unpack themselves and package managers work.
	unpackedIn = regexp.MustCompile(`^/(?:proc|sys|dev|run|tmp|var/tmp|usr/share|usr/lib|lib|usr/local/lib|var/lib/dpkg|etc/alternatives)/`)
)

var errTooMany = errors.New("too many files")

// containerCode reports code that was written into a running container after it started. What an image is made of is not here, and neither are volumes, which
// is where an application keeps what it is meant to write.
func (h *Host) containerCode(ctx context.Context, r *result) error {
	procs, err := h.procs()
	if err != nil {
		return err
	}
	var errs []error
	blind := 0
	for _, c := range sorted(h.containers(procs)) {
		upper := h.upperDir(c)
		if upper == "" {
			blind++
			continue
		}
		var found []string
		left := maxPerUpper
		err := h.walk(ctx, upper, &left, func(p string, fi fs.FileInfo) {
			rel := "/" + strings.TrimPrefix(strings.TrimPrefix(p, upper), "/")
			if h.ownCode(c, rel, fi) {
				found = append(found, rel)
			}
		})
		switch {
		case gone(err): // it has stopped
			continue
		case err != nil:
			errs = append(errs, fmt.Errorf("container %s: %w", c.name, err))
		}
		slices.Sort(found)
		if len(found) > maxNamedFiles {
			r.add(sensorevent.StateContainerCode, c.name+": many files", "", "%d files with code were written into the running container %s (%s), among them %s", len(found), c.name, c.image, strings.Join(found[:maxNamedFiles], ", "))
			continue
		}
		for _, p := range found {
			r.add(sensorevent.StateContainerCode, c.name+": "+p, "", "%s was written into the running container %s (%s) and is not part of its image", p, c.name, c.image)
		}
	}
	if blind > 0 {
		errs = append(errs, fmt.Errorf("what %d containers wrote could not be looked at: their storage is not overlayfs", blind))
	}
	return errors.Join(errs...)
}

// ownCode reports whether a file in the writable layer is code nobody expects there.
func (h *Host) ownCode(c *container, p string, fi fs.FileInfo) bool {
	if fi.Size() == 0 || generated.MatchString(p) {
		return false
	}
	if !webCode.MatchString(p) && (!otherCode.MatchString(p) || unpackedIn.MatchString(p)) {
		return false
	}
	// The time of the inode: that of the content can be set to anything.
	at := fi.ModTime()
	if t, ok := changed(fi); ok {
		at = t
	}
	for _, start := range []time.Time{c.created, c.started} {
		if !start.IsZero() && at.After(start.Add(-time.Minute)) && at.Before(start.Add(startWindow)) {
			return false
		}
	}
	return true
}

func sorted(m map[string]*container) []*container {
	out := make([]*container, 0, len(m))
	for _, c := range m {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b *container) int { return strings.Compare(a.name+a.id, b.name+b.id) })
	return out
}

// walk calls fn for the regular files below dir, on its file system, until left runs out.
func (h *Host) walk(ctx context.Context, dir string, left *int, fn func(p string, fi fs.FileInfo)) error {
	top, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	dev, _ := device(top)
	stack := []string{dir}
	for len(stack) > 0 {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		d := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		entries, err := os.ReadDir(d)
		if err != nil {
			continue // gone, or nobody's business
		}
		for _, e := range entries {
			if *left--; *left < 0 {
				return fmt.Errorf("%w in %s; the rest was not looked at", errTooMany, dir)
			}
			p := filepath.Join(d, e.Name())
			if !e.IsDir() && !e.Type().IsRegular() {
				continue
			}
			fi, err := e.Info()
			if err != nil {
				continue
			}
			if !e.IsDir() {
				fn(p, fi)
			} else if x, _ := device(fi); x == dev {
				stack = append(stack, p)
			}
		}
		h.pace()
	}
	return nil
}

func device(fi fs.FileInfo) (dev, inode uint64) {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Dev), uint64(st.Ino)
	}
	return 0, 0
}

// ---- webshells ----

// signature is a pattern with texts of which a file must hold one to be worth the pattern.
type signature struct {
	what string
	any  []string
	re   *regexp.Regexp
}

// Each of these runs what a request sends, or hides what it runs. An application has no reason for the first, and only a few commercial PHP extensions do the second.
var webSignatures = []signature{
	{"runs a command from the request", []string{"$_", "php://input"},
		regexp.MustCompile(`(?i)(?:^|[^\w>:$])(?:eval|assert|system|passthru|shell_exec|exec|popen|proc_open|pcntl_exec|create_function)\s*\(\s*(?:@?\s*(?:base64_decode|stripslashes|urldecode|rawurldecode|gzinflate|gzuncompress|str_rot13|trim|hex2bin)\s*\(\s*)*@?\s*(?:\$\{?_(?:GET|POST|REQUEST|COOKIE)\b|file_get_contents\s*\(\s*['"]php://input)`)},
	{"runs a command from the request", []string{"$_"}, regexp.MustCompile("`\\s*\\$_(?:GET|POST|REQUEST|COOKIE)\\s*\\[[^`]{0,80}`")},
	{"calls a function the request names", []string{"$_"}, regexp.MustCompile(`\$_(?:GET|POST|REQUEST|COOKIE)\s*\[[^\]\n]{1,60}\]\s*\(\s*@?\$_(?:GET|POST|REQUEST|COOKIE)\b`)},
	{"runs code that is packed twice", []string{"eval"},
		regexp.MustCompile(`(?i)\beval\s*\(\s*(?:gzinflate|gzuncompress|gzdecode|str_rot13|strrev)\s*\(\s*(?:base64_decode|str_rot13|gzinflate|strrev|hex2bin)\s*\(`)},
	{"runs a command from the request", []string{"getParameter"},
		regexp.MustCompile(`(?:getRuntime\s*\(\s*\)\s*\.\s*exec\s*\(|new\s+ProcessBuilder\s*\()[^;]{0,120}\brequest\s*\.\s*getParameter\s*\(`)},
	{"runs a command from the request", []string{"Request"},
		regexp.MustCompile(`(?i)(?:\beval\s*\(\s*Request(?:\.(?:Item|Form|QueryString))?\s*[\[(]|Process\.Start\s*\([^;)]{0,120}\bRequest(?:\.(?:Form|QueryString|Item))?\s*\[)`)},
}

// dropSignatures are for directories anybody can write to. In a repository they could be an example.
var dropSignatures = []signature{
	{"opens a shell on a connection", []string{"/dev/tcp/"}, regexp.MustCompile(`\b(?:ba|z|k)?sh\s+-i\s*[^\n]{0,20}/dev/tcp/[0-9A-Za-z.\-]+/[0-9]{1,5}`)},
	{"opens a shell on a connection", []string{"/bin/sh", "/bin/bash"}, regexp.MustCompile(`\bnc(?:at)?\s+(?:-[a-z]+\s+|[0-9A-Za-z.\-]+\s+)*-[a-z]*e\s*/bin/(?:ba)?sh\b`)},
	{"opens a shell on a connection", []string{"dup2"}, regexp.MustCompile(`(?s)socket\.socket\(.{0,300}os\.dup2\(.{0,300}(?:/bin/(?:ba)?sh|pty\.spawn)`)},
}

var (
	webRoots = []string{"/var/www", "/srv/www", "/srv/http", "/usr/share/nginx/html", "/var/lib/tomcat*/webapps", "/opt/tomcat*/webapps", "/usr/local/tomcat/webapps",
		"/home/*/public_html", "/home/*/www"}
	containerRoots = []string{"/var/www", "/usr/share/nginx/html", "/usr/local/tomcat/webapps", "/app/public", "/opt/bitnami/*/htdocs", "/tmp", "/var/tmp"}
	dropPlaces     = []string{"/tmp", "/var/tmp", "/dev/shm"}
)

// webshells looks into the code in web directories and into what lies in directories everybody can write to, on the host and in its running containers, volumes included.
func (h *Host) webshells(ctx context.Context, r *result) error {
	type place struct {
		dir, name string
		drop      bool
	}
	var places []place
	add := func(root, prefix string, patterns []string) {
		for _, p := range patterns {
			found, _ := filepath.Glob(filepath.Join(root+"/", p))
			for _, dir := range found {
				rel, err := filepath.Rel(root+"/", dir)
				if err != nil {
					continue
				}
				real, err := inRoot(root, rel)
				if err != nil {
					continue
				}
				if fi, err := os.Lstat(real); err == nil && fi.IsDir() {
					places = append(places, place{real, prefix + "/" + rel, slices.Contains(dropPlaces, "/"+rel)})
				}
			}
		}
	}
	add(h.Root, "", append(slices.Clone(dropPlaces), webRoots...))
	procs, err := h.procs()
	if err != nil {
		return err
	}
	for _, c := range sorted(h.containers(procs)) {
		add(h.abs(path.Join("/proc", strconv.Itoa(c.pid), "root")), c.name+": ", containerRoots)
	}

	type file struct{ dev, inode uint64 }
	seen := map[file]bool{}
	left, reads := maxWalked, 0
	var errs []error
	for _, pl := range places {
		err := h.walk(ctx, pl.dir, &left, func(p string, fi fs.FileInfo) {
			dev, inode := device(fi)
			if k := (file{dev, inode}); inode != 0 && seen[k] { // a volume is seen on the host and in the container
				return
			} else {
				seen[k] = true
			}
			isCode := webCode.MatchString(p)
			if fi.Size() == 0 || fi.Size() > maxCodeSize || !isCode && !pl.drop || h.decoy(p) {
				return
			}
			if reads++; reads > maxRead {
				return
			}
			b, err := readPlain(p, maxCodeSize)
			h.pace()
			if err != nil {
				return
			}
			if what := signatureOf(b, isCode, pl.drop); what != "" {
				name := pl.name + strings.TrimPrefix(p, pl.dir)
				r.add(sensorevent.StateWebshell, name, "", "%s %s", name, what)
			}
		})
		if err != nil && !gone(err) {
			errs = append(errs, err)
			if ctx.Err() != nil || errors.Is(err, errTooMany) {
				break
			}
		}
	}
	if reads > maxRead {
		errs = append(errs, fmt.Errorf("more than %d files with code; the rest was not looked into", maxRead))
	}
	return errors.Join(errs...)
}

// signatureOf says what is wrong with a file, "" when nothing is known to be.
func signatureOf(b []byte, code, drop bool) string {
	var all []signature
	if code || bytes.Contains(b, []byte("<?php")) || bytes.Contains(b, []byte("<%")) {
		all = append(all, webSignatures...)
	}
	if drop {
		if i := bytes.IndexByte(b[:min(len(b), 1000)], 0); i >= 0 {
			return "" // not text
		}
		all = append(all, dropSignatures...)
	}
	for _, s := range all {
		if slices.ContainsFunc(s.any, func(t string) bool { return bytes.Contains(b, []byte(t)) }) && s.re.Match(b) {
			return s.what
		}
	}
	return ""
}

func (h *Host) decoy(full string) bool {
	return slices.ContainsFunc(h.Decoys, func(d string) bool { return h.abs(d) == full })
}
