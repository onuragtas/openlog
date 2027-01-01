package inventory

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/hostfs"
)

// What the repositories of a Debian or Ubuntu host offer for its installed packages, read from the package lists that apt-get
// update left there. Without it nobody can say why "install the fixed version" does nothing on a host: the distribution can have
// stopped building a package, and then the old one stays for ever.
//
// The files are read and apt is not run: building its cache takes more memory than the agent may use, and an agent in a container
// has no apt. A host has 20 to 160 MB of lists, so they are read in the background, in small steps, and only when they changed.

const (
	aptListsDir = "/var/lib/apt/lists"
	// maxAptLists bounds what is read at all.
	maxAptLists = 1 << 30
	// aptRescanGap is the shortest time between two readings.
	aptRescanGap = time.Hour
	// aptStep is read at once, followed by aptPause: about 20 MB a second.
	aptStep  = 1 << 20
	aptPause = 50 * time.Millisecond
)

// aptOffers keeps the last reading of the lists. The zero value is ready.
type aptOffers struct {
	mu      sync.Mutex
	running bool
	at      time.Time // when the last reading began
	last    *aptScan
	reads   uint64
}

// PackageListsRead counts how often the lists were read. A new number means that a snapshot can say more than the last one did.
func (c *Collector) PackageListsRead() uint64 {
	c.offers.mu.Lock()
	defer c.offers.mu.Unlock()
	return c.offers.reads
}

// debVersion is a version of a binary package with that of its source.
type debVersion struct{ binary, source string }

// aptOffer is what the lists have of one package for one architecture.
type aptOffer struct {
	// newest is what apt would install. backport is from a repository that apt only follows for what came from it.
	newest, backport debVersion
	// source is where the package is built from, "" when the lists name several.
	source string
}

// aptScan is one reading of the lists.
type aptScan struct {
	stamp  string
	wanted map[string]bool // the names of the packages and sources it looked for
	native string
	// offers by package and architecture.
	offers map[[2]string]*aptOffer
	// built is the newest version of a source that the distribution itself has packages of, by source and architecture.
	built map[[2]string]string
}

// annotate says of each package what the repositories have that the host has not, and reports whether the lists were read for all of
// them. What is not known yet is read in the background, for the next snapshot.
func (o *aptOffers) annotate(fs *hostfs.FS, distribution string, pkgs []Package, now time.Time) bool {
	files, stamp := aptListFiles(fs)
	if len(files) == 0 {
		return false
	}
	wanted, native := map[string]bool{}, ""
	for _, p := range pkgs {
		if p.Manager == "dpkg" {
			wanted[p.Name], wanted[p.Source] = true, true
			if p.Name == "dpkg" {
				native = p.Arch
			}
		}
	}
	if len(wanted) == 0 {
		return false
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	covers := o.last != nil
	if covers {
		for name := range wanted {
			if !o.last.wanted[name] {
				covers = false
				break
			}
		}
	}
	if (!covers || o.last.stamp != stamp) && !o.running && (o.at.IsZero() || now.Sub(o.at) >= aptRescanGap) {
		o.running, o.at = true, now
		go func() {
			s, err := scanAptLists(fs, files, distribution, wanted, native, aptPause)
			o.mu.Lock()
			defer o.mu.Unlock()
			o.running = false
			if err == nil {
				s.stamp, o.last = stamp, s
				o.reads++
			} else {
				o.last = nil
			}
		}()
	}
	if !covers {
		return false
	}
	for i := range pkgs {
		if pkgs[i].Manager == "dpkg" {
			o.last.compare(&pkgs[i])
		}
	}
	return true
}

// aptListFiles names the package lists, and stamps them together with the files that describe their repositories. There are none
// when one of them cannot be read: what is missing from a part of the lists proves nothing.
func aptListFiles(fs *hostfs.FS) (files []string, stamp string) {
	entries, err := fs.ReadDir(aptListsDir)
	if err != nil {
		return nil, ""
	}
	var b strings.Builder
	var size int64
	for _, e := range entries {
		name := e.Name()
		if strings.Contains(name, "_Packages.") { // apt was told to keep them compressed, as in the images of Docker
			return nil, ""
		}
		packages := strings.HasSuffix(name, "_Packages")
		if !packages && !strings.HasSuffix(name, "Release") {
			continue
		}
		fi, err := fs.Stat(path.Join(aptListsDir, name)) // follows the links apt makes to a repository on the same machine
		if err != nil {
			return nil, ""
		}
		fmt.Fprintf(&b, "%s %d %d\n", name, fi.Size(), fi.ModTime().UnixNano())
		if packages {
			files = append(files, name)
			size += fi.Size()
		}
	}
	if size > maxAptLists {
		return nil, ""
	}
	return files, b.String()
}

// aptRelease is what a repository says about itself.
type aptRelease struct {
	origin string
	// notAutomatic: nothing is installed from it unless asked for. upgrades: but what came from it is kept up to date.
	notAutomatic, upgrades bool
}

func readAptRelease(fs *hostfs.FS, list string) aptRelease {
	var r aptRelease
	// …_dists_noble-updates_main_binary-amd64_Packages belongs to …_dists_noble-updates_InRelease.
	for prefix := strings.TrimSuffix(list, "_Packages"); prefix != ""; {
		for _, name := range []string{"_InRelease", "_Release"} {
			f, err := fs.Open(path.Join(aptListsDir, prefix+name))
			if err != nil {
				continue
			}
			defer f.Close()
			lines := bufio.NewScanner(io.LimitReader(f, 64<<10))
			for lines.Scan() {
				k, v, _ := strings.Cut(lines.Text(), ":")
				switch v = strings.TrimSpace(v); k {
				case "Origin":
					r.origin = v
				case "NotAutomatic":
					r.notAutomatic = v == "yes"
				case "ButAutomaticUpgrades":
					r.upgrades = v == "yes"
				case "MD5Sum", "SHA1", "SHA256", "SHA512":
					return r
				}
			}
			return r
		}
		prefix = prefix[:max(strings.LastIndexByte(prefix, '_'), 0)]
	}
	return r
}

func scanAptLists(fs *hostfs.FS, files []string, distribution string, wanted map[string]bool, native string, pause time.Duration) (*aptScan, error) {
	s := &aptScan{wanted: wanted, native: native, offers: map[[2]string]*aptOffer{}, built: map[[2]string]string{}}
	for _, name := range files {
		r := readAptRelease(fs, name)
		if r.notAutomatic && !r.upgrades {
			continue
		}
		f, err := fs.Open(path.Join(aptListsDir, name))
		if err != nil {
			return nil, err
		}
		err = s.read(f, r, distribution != "" && strings.EqualFold(r.origin, distribution), pause)
		f.Close()
		if err != nil {
			return nil, err
		}
	}
	return s, nil
}

// read takes one list. Most of its lines are of no interest, so they are looked at in the buffer and not copied.
func (s *aptScan) read(f io.Reader, r aptRelease, own bool, pause time.Duration) error {
	in := bufio.NewReaderSize(f, 64<<10)
	var name, arch, version, source string
	var read int
	end := func() {
		if name != "" && version != "" {
			s.add(name, arch, version, source, r, own)
		}
		name, arch, version, source = "", "", "", ""
	}
	skip := false // the rest of a line that is longer than the buffer
	for {
		line, err := in.ReadSlice('\n')
		if err != nil && err != io.EOF && err != bufio.ErrBufferFull {
			return err
		}
		if read += len(line); read >= aptStep {
			read = 0
			time.Sleep(pause)
		}
		if !skip {
			switch value := func(field string) string { return string(bytes.TrimSpace(line[len(field):])) }; {
			case len(bytes.TrimSpace(line)) == 0:
				end()
			case bytes.HasPrefix(line, []byte("Package:")):
				name = value("Package:")
			case bytes.HasPrefix(line, []byte("Architecture:")):
				arch = value("Architecture:")
			case bytes.HasPrefix(line, []byte("Version:")):
				version = value("Version:")
			case bytes.HasPrefix(line, []byte("Source:")):
				source = value("Source:")
			}
		}
		if err == io.EOF {
			end()
			return nil
		}
		skip = err == bufio.ErrBufferFull
	}
}

func (s *aptScan) add(name, arch, version, sourceField string, r aptRelease, own bool) {
	source, sourceVersion := parseDpkgSource(sourceField)
	if source == "" {
		source = name
	}
	if sourceVersion == "" {
		sourceVersion = version
	}
	if own && !r.notAutomatic && s.wanted[source] {
		if k := [2]string{source, arch}; s.built[k] == "" || compareDebVersions(sourceVersion, s.built[k]) > 0 {
			s.built[k] = sourceVersion
		}
	}
	if !s.wanted[name] {
		return
	}
	o := s.offers[[2]string{name, arch}]
	if o == nil {
		o = &aptOffer{source: source}
		s.offers[[2]string{name, arch}] = o
	}
	if o.source != source {
		o.source = ""
	}
	at := &o.newest
	if r.notAutomatic {
		at = &o.backport
	}
	at.raise(debVersion{version, sourceVersion})
}

func (v *debVersion) raise(o debVersion) {
	if o.binary != "" && (v.binary == "" || compareDebVersions(o.binary, v.binary) > 0) {
		*v = o
	}
}

// compare fills in Candidate or DroppedIn.
func (s *aptScan) compare(p *Package) {
	// A package can change between one build per architecture and one for all.
	archs := []string{p.Arch, "all"}
	if p.Arch == "all" {
		archs[0] = s.native
	}
	var newest, backport debVersion
	source := p.Source
	for _, arch := range archs {
		if o := s.offers[[2]string{p.Name, arch}]; o != nil {
			newest.raise(o.newest)
			backport.raise(o.backport)
			if o.source != p.Source {
				source = ""
			}
		}
	}
	if compareDebVersions(p.Version, newest.binary) > 0 { // it is not from there
		newest.raise(backport)
	}
	if newest.binary != "" && compareDebVersions(newest.binary, p.Version) > 0 {
		p.Candidate = newest.source
		return
	}
	if source == "" {
		return // built from something else now
	}
	// The architectures of a source are built at different times, so a package of one is only missed next to others of the same.
	built := s.built[[2]string{source, p.Arch}]
	if p.Arch == "all" {
		if v := s.built[[2]string{source, s.native}]; built == "" || v != "" && compareDebVersions(v, built) > 0 {
			built = v
		}
	}
	installed := p.SourceVersion
	if installed == "" {
		installed = p.Version
	}
	if built != "" && compareDebVersions(built, installed) > 0 {
		p.DroppedIn = built
	}
}

// compareDebVersions orders two versions as deb-version(7) says: epoch, upstream version, revision.
func compareDebVersions(a, b string) int {
	split := func(v string) (epoch, upstream, revision string) {
		if e, rest, ok := strings.Cut(v, ":"); ok {
			epoch, v = e, rest
		}
		if i := strings.LastIndexByte(v, '-'); i >= 0 {
			return epoch, v[:i], v[i+1:]
		}
		return epoch, v, ""
	}
	ea, ua, ra := split(a)
	eb, ub, rb := split(b)
	for _, p := range [][2]string{{ea, eb}, {ua, ub}, {ra, rb}} {
		if c := compareDebPart(p[0], p[1]); c != 0 {
			return c
		}
	}
	return 0
}

func compareDebPart(a, b string) int {
	digit := func(s string) bool { return s != "" && s[0] >= '0' && s[0] <= '9' }
	// "~" comes before the end, the end before letters, and letters before everything else.
	order := func(s string) int {
		switch {
		case s == "" || digit(s):
			return 0
		case s[0] == '~':
			return -1
		case s[0]|0x20 >= 'a' && s[0]|0x20 <= 'z':
			return int(s[0])
		}
		return int(s[0]) + 256
	}
	number := func(s string) (n, rest string) {
		i := 0
		for digit(s[i:]) {
			i++
		}
		return strings.TrimLeft(s[:i], "0"), s[i:]
	}
	for a != "" || b != "" {
		for a != "" && !digit(a) || b != "" && !digit(b) {
			if d := order(a) - order(b); d != 0 {
				return d
			}
			a, b = a[1:], b[1:]
		}
		var x, y string
		x, a = number(a)
		y, b = number(b)
		if len(x) != len(y) {
			return len(x) - len(y)
		}
		if c := strings.Compare(x, y); c != 0 {
			return c
		}
	}
	return 0
}
