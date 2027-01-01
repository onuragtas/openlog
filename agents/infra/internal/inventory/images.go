package inventory

import (
	"archive/tar"
	"context"
	"debug/buildinfo"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/procfs"
	"github.com/onuragtas/openlog/agents/infra/internal/rpmdb"
)

// What is inside the images that run on this host (semantic-conventions §3, D-187): the packages of the distribution in it, which release that is, and
// the version of the program it is for. It is read once per image, from one of its containers, through the Docker API that the agent uses already
// (GET /containers/{id}/archive). Nothing is started in a container and nothing is written to it.

// CategoryContainerImage is the inventory category.
const CategoryContainerImage = "container_image"

// Limits. An image is read once, so they only matter for odd ones.
const (
	maxImageFile     = 32 << 20  // a package database in text
	maxImageRPM      = 256 << 20 // one in SQLite
	maxImageProgram  = 256 << 20 // a Go program
	maxImagesPerTime = 20
	imagesTimeout    = 45 * time.Second
	maxImagePackages = 5000
	maxImageUsers    = 50
)

// Reasons why an image has no packages in the inventory.
const (
	ImageNoPackages = "no_packages" // no package manager: only a program, or an image built from scratch
	ImageRPMFormat  = "rpm_format"  // an rpm database of before 2020, which needs rpm to be read
	ImageNotRead    = "not_read"    // the Docker API refused it or did not answer
)

// ContainerImage is the body of a "container_image" item.
type ContainerImage struct {
	ID string `json:"image_id"`
	// References are the names the containers were started with (postgres:16), and Containers the names of those that run.
	References []string `json:"references"`
	Containers []string `json:"containers"`
	// From os-release; empty without one.
	OSID      string `json:"os_id,omitempty"`
	OSVersion string `json:"os_version_id,omitempty"`
	OSName    string `json:"os_name,omitempty"`
	// Manager is dpkg, apk or rpm, and Packages are [name, version, source, source version, module] without empty ends: an image has hundreds.
	Manager  string     `json:"manager,omitempty"`
	Packages [][]string `json:"packages,omitempty"`
	// Versions are the variables in which official images name what they contain, such as PG_VERSION. No other variable is read into the inventory.
	Versions map[string]string `json:"versions,omitempty"`
	// Go is the version of Go that the image's program was built with.
	Go string `json:"go,omitempty"`
	// Skipped is why Packages is empty.
	Skipped string `json:"skipped,omitempty"`
}

// ImageSource is the part of the Docker API that reading an image needs.
type ImageSource interface {
	Stream(ctx context.Context, uri string) (io.ReadCloser, error)
}

// Images reads images and remembers them.
type Images struct {
	Source ImageSource
	TmpDir string // "" = the system's

	known map[string]*ContainerImage
}

// Read returns the images of the running Docker containers. Those it has no time for come with the next inventory.
func (m *Images) Read(cs []Container) []ContainerImage {
	ctx, cancel := context.WithTimeout(context.Background(), imagesTimeout)
	defer cancel()
	type use struct {
		from       string // a container to read it from
		refs, name []string
	}
	uses := map[string]*use{}
	var ids []string
	for _, c := range cs {
		if c.State != "running" || c.Runtime != "docker" || !strings.HasPrefix(c.ImageID, "sha256:") {
			continue
		}
		u := uses[c.ImageID]
		if u == nil {
			u = &use{from: c.ID}
			uses[c.ImageID] = u
			ids = append(ids, c.ImageID)
		}
		u.name = append(u.name, c.Name)
		// Docker shows the id of an image whose name has moved on to a newer one.
		if !strings.Contains(c.Image, "sha256:") && !bareID.MatchString(c.Image) && !slices.Contains(u.refs, c.Image) {
			u.refs = append(u.refs, c.Image)
		}
	}
	sort.Strings(ids)
	live, fresh := map[string]*ContainerImage{}, 0
	out := make([]ContainerImage, 0, len(ids))
	for _, id := range ids {
		img, u := m.known[id], uses[id]
		if img == nil {
			if fresh++; fresh > maxImagesPerTime || ctx.Err() != nil {
				continue
			}
			img = m.read(ctx, id, u.from)
		}
		if img.Skipped != ImageNotRead {
			live[id] = img
		}
		x := *img
		x.References, x.Containers = slices.Clone(u.refs), u.name[:min(len(u.name), maxImageUsers)]
		if len(x.References) == 0 && len(img.References) > 0 {
			x.References = img.References
		}
		if x.References == nil {
			x.References = []string{}
		}
		sort.Strings(x.References)
		sort.Strings(x.Containers)
		out = append(out, x)
	}
	m.known = live
	return out
}

var (
	bareID = regexp.MustCompile(`^[0-9a-f]{12,64}$`)
	// versionVars are set by the official images of Docker Hub, and inherited by what is built on them.
	versionVars = []string{"PG_VERSION", "PG_MAJOR", "REDIS_VERSION", "VALKEY_VERSION", "MYSQL_VERSION", "MYSQL_MAJOR", "MARIADB_VERSION", "MONGO_VERSION", "RABBITMQ_VERSION",
		"NGINX_VERSION", "NODE_VERSION", "PYTHON_VERSION", "PHP_VERSION", "RUBY_VERSION", "GOLANG_VERSION", "JAVA_VERSION", "TOMCAT_VERSION", "HAPROXY_VERSION", "HTTPD_VERSION"}
	versionValue = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.:+~_-]{0,59}$`)
)

func (m *Images) read(ctx context.Context, id, container string) (img *ContainerImage) {
	img = &ContainerImage{ID: id}
	// The files were made by whoever made the image, and a database that breaks a parser must not take the inventory with it.
	defer func() {
		if recover() != nil {
			img = &ContainerImage{ID: id, References: img.References, Skipped: ImageNoPackages}
		}
	}()
	var c struct {
		Path   string `json:"Path"`
		Config struct {
			Image string   `json:"Image"`
			Env   []string `json:"Env"`
		} `json:"Config"`
	}
	if err := m.json(ctx, "/containers/"+container+"/json", &c); err != nil {
		img.Skipped = ImageNotRead
		return img
	}
	if c.Config.Image != "" && !strings.Contains(c.Config.Image, "sha256:") && !bareID.MatchString(c.Config.Image) {
		img.References = []string{c.Config.Image}
	}
	for _, e := range c.Config.Env {
		if k, v, ok := strings.Cut(e, "="); ok && slices.Contains(versionVars, k) && versionValue.MatchString(v) {
			if img.Versions == nil {
				img.Versions = map[string]string{}
			}
			img.Versions[k] = v
		}
	}
	for _, p := range []string{"/usr/lib/os-release", "/etc/os-release"} {
		if b, err := m.file(ctx, container, p, 1<<20); err == nil && len(b) > 0 {
			info := procfs.ParseKeyValueFile(b)
			img.OSID, img.OSVersion, img.OSName = info["ID"], info["VERSION_ID"], info["PRETTY_NAME"]
			break
		}
	}
	pkgs, skipped := m.packages(ctx, container)
	if img.Skipped = skipped; skipped == "" {
		img.Manager = pkgs[0].Manager
		sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].Name < pkgs[j].Name })
		for _, p := range pkgs[:min(len(pkgs), maxImagePackages)] {
			row := []string{p.Name, p.Version, p.Source, p.SourceVersion, p.Module}
			for row[len(row)-1] == "" {
				row = row[:len(row)-1]
			}
			img.Packages = append(img.Packages, row)
		}
	}
	if path.IsAbs(c.Path) {
		img.Go = m.goVersion(ctx, container, c.Path)
	}
	return img
}

func (m *Images) json(ctx context.Context, uri string, out any) error {
	r, err := m.Source.Stream(ctx, uri)
	if err != nil {
		return err
	}
	defer r.Close()
	return json.NewDecoder(io.LimitReader(r, 8<<20)).Decode(out)
}

var errTooLarge = errors.New("the file is larger than any expected one")

// archive hands over the files at a path of a container. A path that does not exist is an error.
func (m *Images) archive(ctx context.Context, container, name string, limit int64, file func(h *tar.Header, r io.Reader) error) error {
	r, err := m.Source.Stream(ctx, "/containers/"+container+"/archive?path="+url.QueryEscape(name))
	if err != nil {
		return err
	}
	defer r.Close()
	tr := tar.NewReader(r)
	for total := int64(0); ; {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag == tar.TypeReg {
			if total += h.Size; total > limit {
				return fmt.Errorf("%s: %w", name, errTooLarge)
			}
		}
		if err := file(h, tr); err != nil {
			return err
		}
	}
}

// file reads one file; empty when the path is something else.
func (m *Images) file(ctx context.Context, container, name string, limit int64) (out []byte, err error) {
	err = m.archive(ctx, container, name, limit, func(h *tar.Header, r io.Reader) (err error) {
		if h.Typeflag == tar.TypeReg && out == nil {
			out, err = io.ReadAll(r)
		}
		return err
	})
	return out, err
}

// packages reads the database of whichever package manager the image has.
func (m *Images) packages(ctx context.Context, container string) (list []Package, skipped string) {
	if b, err := m.file(ctx, container, DpkgStatusPath, maxImageFile); err == nil {
		list = ParseDpkgStatus(b)
	}
	if len(list) == 0 { // images without a shell keep one file per package
		var all strings.Builder
		_ = m.archive(ctx, container, DpkgStatusPath+".d", maxImageFile, func(h *tar.Header, r io.Reader) error {
			if h.Typeflag != tar.TypeReg || strings.HasSuffix(h.Name, ".md5sums") {
				return nil
			}
			b, err := io.ReadAll(r)
			all.WriteString("Status: install ok installed\n" + strings.TrimSpace(string(b)) + "\n\n")
			return err
		})
		list = ParseDpkgStatus([]byte(all.String()))
	}
	for _, p := range []string{ApkInstalledPath, "/usr/lib/apk/db/installed"} {
		if len(list) == 0 {
			if b, err := m.file(ctx, container, p, maxImageFile); err == nil {
				list = ParseApkInstalled(b)
			}
		}
	}
	for _, p := range RpmSQLitePaths {
		if len(list) == 0 {
			_ = m.copied(ctx, container, p, maxImageRPM, func(file string) {
				pkgs, _ := rpmdb.ReadSQLite(file)
				for _, p := range pkgs {
					pkg := Package{Manager: "rpm", Name: p.Name, Version: p.Version, Module: p.Module}
					if p.SourceName != "" {
						pkg.setSource(p.SourceName, p.SourceVersion)
					}
					list = append(list, pkg)
				}
			})
		}
	}
	switch {
	case len(list) > 0:
		return list, ""
	case ctx.Err() != nil:
		return nil, ImageNotRead
	}
	for _, p := range []string{"/var/lib/rpm/Packages", "/usr/lib/sysimage/rpm/Packages.db"} {
		found := false
		_ = m.archive(ctx, container, p, 1<<40, func(*tar.Header, io.Reader) error { found = true; return io.EOF })
		if found {
			return nil, ImageRPMFormat
		}
	}
	return nil, ImageNoPackages
}

// copied puts a file of a container into a temporary one for as long as use needs it.
func (m *Images) copied(ctx context.Context, container, name string, limit int64, use func(file string)) error {
	return m.archive(ctx, container, name, limit, func(h *tar.Header, r io.Reader) error {
		if h.Typeflag != tar.TypeReg {
			return nil
		}
		f, err := os.CreateTemp(m.TmpDir, "openlog-image-")
		if err != nil {
			return err
		}
		defer os.Remove(f.Name())
		_, err = io.Copy(f, r)
		if err = errors.Join(err, f.Close()); err == nil {
			use(f.Name())
		}
		return err
	})
}

// goVersion returns the version of Go a program was built with, "" when it is no Go program.
func (m *Images) goVersion(ctx context.Context, container, name string) (version string) {
	for range 2 { // a link is followed once
		link := ""
		err := m.archive(ctx, container, name, maxImageProgram, func(h *tar.Header, r io.Reader) error {
			if h.Typeflag == tar.TypeSymlink {
				link = h.Linkname
				return nil
			}
			magic := make([]byte, 4)
			if h.Typeflag != tar.TypeReg || h.Size < 1<<16 {
				return nil
			}
			if _, err := io.ReadFull(r, magic); err != nil || string(magic) != "\x7fELF" {
				return io.EOF // a script; the rest need not be read
			}
			f, err := os.CreateTemp(m.TmpDir, "openlog-image-")
			if err != nil {
				return err
			}
			defer os.Remove(f.Name())
			defer f.Close()
			if _, err := f.Write(magic); err != nil {
				return err
			}
			if _, err := io.Copy(f, r); err != nil {
				return err
			}
			if info, err := buildinfo.Read(f); err == nil {
				version = info.GoVersion
			}
			return nil
		})
		if err != nil || link == "" {
			return version
		}
		if !path.IsAbs(link) {
			link = path.Join(path.Dir(name), link)
		}
		name = link
	}
	return version
}
