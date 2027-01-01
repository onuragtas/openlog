package security

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/vuln"
)

// Images that run in containers (docs/contracts/security.md §15, D-187): packages with known vulnerabilities, and programs and systems whose support has ended.
// What is in them was read by the infra agent and compared by the vulnerability matcher (internal/vuln/images.go). A finding is about an image under its name
// and not about a container: ten containers of one image are fixed once.

// CategoryImage are container images that run on hosts. Built-in rules only.
const CategoryImage = "container_image"

// States of an image.
const (
	ImageExploited    = "packages_exploited"
	ImageCritical     = "packages_critical"
	ImageOutdated     = "packages_high"
	ImageProductEnded = "product_ended"
	ImageOSEnded      = "os_ended"
	ImageGoEnded      = "go_ended"
)

const (
	imageEvery = 10 * time.Minute
	// imageFresh is how old the last match may be. When the matcher stands still, nothing is concluded.
	imageFresh = 26 * time.Hour
	// maxImageRows bounds the images of one organization.
	maxOrgImages = 5000
	imageScope   = "image:"
)

// imageProducts are the variables in which official images name their version, and the names of those images. The second of a product counts when the first is
// missing.
var imageProducts = []struct {
	product, shown string
	vars, names    []string
	// grace: a project that ends a release line every few months is only reported when the line ended that long ago.
	grace time.Duration
}{
	{"postgresql", "PostgreSQL", []string{"PG_VERSION", "PG_MAJOR"}, []string{"postgres", "bitnami/postgresql", "postgis/postgis"}, 0},
	{"redis", "Redis", []string{"REDIS_VERSION"}, []string{"redis", "bitnami/redis"}, 0},
	{"valkey", "Valkey", []string{"VALKEY_VERSION"}, []string{"valkey/valkey"}, 0},
	{"mysql", "MySQL", []string{"MYSQL_VERSION", "MYSQL_MAJOR"}, []string{"mysql", "bitnami/mysql"}, 0},
	{"mariadb", "MariaDB", []string{"MARIADB_VERSION"}, []string{"mariadb", "bitnami/mariadb"}, 0},
	{"mongodb", "MongoDB", []string{"MONGO_VERSION"}, []string{"mongo", "bitnami/mongodb", "mongodb/mongodb-community-server"}, 0},
	{"rabbitmq", "RabbitMQ", []string{"RABBITMQ_VERSION"}, []string{"rabbitmq", "bitnami/rabbitmq"}, halfYear},
	{"elasticsearch", "Elasticsearch", nil, []string{"elasticsearch", "elasticsearch/elasticsearch"}, 2 * halfYear},
	{"opensearch", "OpenSearch", nil, []string{"opensearchproject/opensearch"}, 0},
	{"kafka", "Apache Kafka", nil, []string{"apache/kafka", "bitnami/kafka"}, 2 * halfYear},
	{"memcached", "Memcached", nil, []string{"memcached"}, 0},
	{"nginx", "nginx", []string{"NGINX_VERSION"}, []string{"nginx", "nginxinc/nginx-unprivileged"}, 2 * halfYear},
	{"httpd", "Apache HTTP Server", []string{"HTTPD_VERSION"}, []string{"httpd"}, 0},
	{"haproxy", "HAProxy", []string{"HAPROXY_VERSION"}, []string{"haproxy"}, halfYear},
	{"traefik", "Traefik", nil, []string{"traefik"}, 2 * halfYear},
	{"tomcat", "Apache Tomcat", []string{"TOMCAT_VERSION"}, []string{"tomcat"}, 0},
	{"keycloak", "Keycloak", nil, []string{"keycloak/keycloak"}, 2 * halfYear},
	{"grafana", "Grafana", nil, []string{"grafana/grafana", "grafana/grafana-oss", "grafana/grafana-enterprise"}, 2 * halfYear},
	{"nodejs", "Node.js", []string{"NODE_VERSION"}, []string{"node"}, 0},
	{"python", "Python", []string{"PYTHON_VERSION"}, []string{"python"}, 0},
	{"php", "PHP", []string{"PHP_VERSION"}, []string{"php"}, 0},
	{"ruby", "Ruby", []string{"RUBY_VERSION"}, []string{"ruby"}, 0},
	{"java", "Java", []string{"JAVA_VERSION"}, []string{"eclipse-temurin"}, 0},
}

const halfYear = 183 * 24 * time.Hour

var versionNumbers = regexp.MustCompile(`\d+(?:\.\d+)*`)

// releaseLine finds the line a version belongs to: 16.4-1.pgdg12 is of 16, 1.27.3 of 1.27.
func releaseLine(product, version string) (line, ended string, ok bool) {
	if _, after, found := strings.Cut(version, ":"); found { // without the epoch of a package
		version = after
	}
	for v := versionNumbers.FindString(version); v != ""; {
		if end, ok := productReleases[product][v]; ok {
			return v, end, true
		}
		i := strings.LastIndexByte(v, '.')
		if i < 0 {
			break
		}
		v = v[:i]
	}
	return "", "", false
}

// endedOn reports whether support ended at least grace before a day.
func endedOn(end string, grace time.Duration, now time.Time) bool {
	t, err := time.Parse(time.DateOnly, end)
	return err == nil && now.Sub(t) > 24*time.Hour+grace
}

// imageRepository splits a reference into the repository without the registry of Docker Hub, and the tag.
func imageRepository(ref string) (repository, tag string) {
	ref, _, _ = strings.Cut(ref, "@")
	repository = imageName(ref)
	tag = strings.TrimPrefix(strings.TrimPrefix(ref, repository), ":")
	for _, p := range []string{"docker.io/", "index.docker.io/", "library/", "docker.elastic.co/", "quay.io/", "public.ecr.aws/docker/"} {
		repository = strings.TrimPrefix(repository, p)
	}
	return strings.TrimPrefix(repository, "library/"), tag
}

// runningImage is a row of container_images.
type runningImage struct {
	id         string
	refs       []string
	hosts      []vuln.ImageHost
	osID       string
	osVersion  string
	osName     string
	versions   map[string]string
	goVersion  string
	coverage   string
	vulnerable []vuln.VulnerablePackage
}

// name is what the image is called; images without a name are known by the start of their id, as Docker shows them.
func (x *runningImage) name() string {
	if len(x.refs) > 0 {
		return x.refs[0]
	}
	id := strings.TrimPrefix(x.id, "sha256:")
	return id[:min(len(id), 12)]
}

func (x *runningImage) where() string {
	var out []string
	for i, h := range x.hosts {
		if i == 5 {
			out = append(out, fmt.Sprintf("%d more", len(x.hosts)-i))
			break
		}
		names := h.Containers[:min(len(h.Containers), 5)]
		if more := len(h.Containers) - len(names); more > 0 {
			names = append(slices.Clone(names), fmt.Sprintf("%d more", more))
		}
		out = append(out, orDefault(h.HostName, h.HostID)+" ("+strings.Join(names, ", ")+")")
	}
	return "Runs on " + strings.Join(out, ", ") + "."
}

// imageState is one thing that is wrong with an image.
type imageState struct{ state, product, text, exploited string }

// judgeImage says what is wrong with an image: at most one finding about its packages, and one about what has ended.
func judgeImage(x *runningImage, now time.Time) []imageState {
	var out []imageState
	if s, ok := x.packages(); ok {
		out = append(out, s)
	}
	for _, p := range imageProducts {
		line, end, ok := "", "", false
		for _, v := range p.vars {
			if x.versions[v] != "" && !ok {
				line, end, ok = releaseLine(p.product, x.versions[v])
			}
		}
		for _, r := range x.refs {
			if repository, tag := imageRepository(r); !ok && slices.Contains(p.names, repository) {
				line, end, ok = releaseLine(p.product, tag)
			}
		}
		if ok && endedOn(end, p.grace, now) {
			out = append(out, imageState{state: ImageProductEnded, product: p.shown + " " + line, text: fmt.Sprintf("%s %s gets no security updates since %s. %s", p.shown, line, end, x.where())})
		}
	}
	if slices.ContainsFunc(out, func(s imageState) bool { return s.state == ImageProductEnded }) {
		return out // a newer image brings a newer system along
	}
	if state, release, text := osState(x.osID, x.osVersion, x.osName, now); state != "" {
		out = append(out, imageState{state: ImageOSEnded, product: orDefault(x.osName, release), text: text + ". " + x.where()})
	}
	// Of other people's programs: they build with an old Go for months, and nobody can change it but them.
	if line, end, ok := releaseLine("go", x.goVersion); ok && endedOn(end, halfYear, now) {
		out = append(out, imageState{state: ImageGoEnded, product: "Go " + line, text: fmt.Sprintf("its program was built with %s, and Go %s gets no security updates since %s. %s", x.goVersion, line, end, x.where())})
	}
	return out
}

func (x *runningImage) packages() (imageState, bool) {
	var (
		s              = imageState{state: ImageOutdated}
		shown, used    []string
		counts         = map[string]int{}
		considered     int
		exploitedCount int
	)
	for _, p := range x.vulnerable {
		if len(p.Exploited) == 0 && p.Severity != SeverityCritical && p.Severity != SeverityHigh {
			continue
		}
		considered++
		switch {
		case len(p.Exploited) > 0:
			s.state = ImageExploited
			exploitedCount++
			for _, c := range p.Exploited {
				if !slices.Contains(used, c) {
					used = append(used, c)
				}
			}
		case p.Severity == SeverityCritical && s.state == ImageOutdated:
			s.state = ImageCritical
		}
		counts[p.Severity]++
		if len(shown) < 8 {
			ids := p.CVEs
			if len(p.Exploited) > 0 {
				ids = p.Exploited
			}
			text := fmt.Sprintf("%s %s (%s", p.Package, p.Version, strings.Join(ids[:min(len(ids), 2)], ", "))
			if more := len(p.CVEs) - min(len(ids), 2); more > 0 {
				text += fmt.Sprintf(" and %d more", more)
			}
			if p.FixedIn != "" {
				text += "; fixed in " + p.FixedIn
			} else {
				text += "; not all fixed yet"
			}
			shown = append(shown, text+")")
		}
	}
	if considered == 0 {
		return s, false
	}
	list := strings.Join(shown, ", ")
	if more := considered - len(shown); more > 0 {
		list += fmt.Sprintf(", and %d more packages", more)
	}
	s.exploited = strings.Join(used[:min(len(used), maxNamedCVEs)], ", ")
	s.text = fmt.Sprintf("%s %s", x.where(), list)
	return s, true
}

// containerImages keeps the findings about images. Nothing is concluded while the matcher does not run.
func (s *sensorRun) containerImages(ctx context.Context) error {
	return s.every(ctx, "images", imageEvery, func(ctx context.Context) error {
		list, known, err := s.e.store.runningImages(ctx, s.st.TenantID, s.now)
		if err != nil || !known {
			return err
		}
		var obs []Observation
		unjudged := map[string]bool{}
		for i := range list {
			x := &list[i]
			if x.coverage == vuln.NotCovered && len(x.vulnerable) == 0 {
				unjudged[x.name()] = true
			}
			for _, w := range judgeImage(x, s.now) {
				e := Event{At: s.now, HostID: x.name(), HostName: x.name(), Category: CategoryImage, Fields: map[string]string{"State": w.state, "Product": w.product, "Image": x.name()}}
				for _, o := range s.match(&e, w.text) {
					o.Kind, o.Scope, o.HostVerified, o.Subject, o.Urgent = KindState, imageScope+"state", nil, Subject{Type: "image", ID: x.name(), Name: x.name()}, w.state == ImageExploited
					if w.exploited != "" {
						o.Context = map[string]string{CtxKnownExploited: w.exploited}
					}
					obs = append(obs, o)
				}
			}
		}
		res, err := s.e.store.syncStatesKeeping(ctx, s.st.OrgID, SourceRules, imageScope+"state", obs, func(image string) bool { return unjudged[image] })
		if err == nil {
			s.e.cFindings.WithLabelValues("opened").Add(float64(res.Opened))
			s.e.cFindings.WithLabelValues("reopened").Add(float64(res.Reopened))
		}
		return err
	})
}

// runningImages returns the images of an organization; known is false when they were not looked at lately.
func (s *Store) runningImages(ctx context.Context, tenantID string, now time.Time) (list []runningImage, known bool, err error) {
	var at time.Time
	err = s.pool.QueryRow(ctx, `SELECT matched_at FROM container_images WHERE tenant_id = '' AND image_id = $1`, vuln.ImagesMatched).Scan(&at)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && now.Sub(at) > imageFresh {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	rows, err := s.pool.Query(ctx, `SELECT image_id, refs, hosts, os_id, os_version, os_name, versions, go_version, coverage, vulnerable FROM container_images WHERE tenant_id = $1
		ORDER BY image_id LIMIT $2`, tenantID, maxOrgImages)
	if err != nil {
		return nil, false, err
	}
	list, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (runningImage, error) {
		var (
			x                  runningImage
			hosts, versions, v []byte
		)
		if err := row.Scan(&x.id, &x.refs, &hosts, &x.osID, &x.osVersion, &x.osName, &versions, &x.goVersion, &x.coverage, &v); err != nil {
			return x, err
		}
		return x, errors.Join(json.Unmarshal(hosts, &x.hosts), json.Unmarshal(versions, &x.versions), json.Unmarshal(v, &x.vulnerable))
	})
	return list, err == nil, err
}
