package posture

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// service is a program with an address that is meant for administrators. Many come without a password, because they expect to be reached from this host only.
type service struct {
	name string
	// comm are names of its process; title matches its command line, for programs that an interpreter runs.
	comm  []string
	title *regexp.Regexp
	// control: who may talk to it controls the host, or reads the secrets it keeps. Otherwise it only tells.
	control bool
	// The question: a path that is answered only to those who are let in, and that changes nothing. body makes it a POST.
	path, body string
	tls        bool
	// lets is part of the answer to somebody who is let in.
	lets string
	// ports are asked; nil = all it listens on.
	ports []uint16
}

var services = []service{
	{name: "Docker API", comm: []string{"dockerd"}, control: true, path: "/version", lets: `"ApiVersion"`},
	{name: "kubelet", comm: []string{"kubelet"}, control: true, path: "/runningpods/", tls: true, lets: `"items"`, ports: []uint16{10250}},
	{name: "etcd", comm: []string{"etcd"}, control: true, path: "/v3/kv/range", body: `{"key":"AA==","count_only":true}`, lets: `"header"`},
	{name: "Jupyter", title: regexp.MustCompile(`\bjupyter[-_ ]?(?:lab|notebook|server|hub)|\bipykernel`), control: true, path: "/api/status", lets: `"kernels"`},
	{name: "Consul", comm: []string{"consul"}, control: true, path: "/v1/agent/self", lets: `"Config"`},
	{name: "Kafka UI", title: regexp.MustCompile(`kafka-ui|kafbat|kafdrop|akhq`), control: true, path: "/api/clusters", lets: `"name"`},
	{name: "Solr", title: regexp.MustCompile(`-Dsolr\.(?:solr\.home|install\.dir)`), control: true, path: "/solr/admin/info/system?wt=json", lets: `"solr_home"`},
	{name: "CouchDB", title: regexp.MustCompile(`\bcouchdb\b`), control: true, path: "/_all_dbs", lets: `[`},
	{name: "Ollama", comm: []string{"ollama"}, path: "/api/version", lets: `"version"`},
	{name: "Netdata", comm: []string{"netdata"}, path: "/api/v1/info", lets: `"version"`},
	{name: "Prometheus", comm: []string{"prometheus"}, path: "/api/v1/status/buildinfo", lets: `"success"`},
	{name: "Alertmanager", comm: []string{"alertmanager"}, path: "/api/v2/status", lets: `"versionInfo"`},
	{name: "Grafana", comm: []string{"grafana", "grafana-server"}, path: "/api/org", lets: `"name"`},
	{name: "cAdvisor", comm: []string{"cadvisor"}, path: "/api/v1.3/machine", lets: `"num_cores"`},
	{name: "InfluxDB", comm: []string{"influxd"}, path: "/query?q=SHOW+DATABASES", lets: `"results"`},
}

func serviceOf(p *process) *service {
	for i := range services {
		s := &services[i]
		for _, c := range s.comm {
			if p.comm == c {
				return s
			}
		}
		if s.title != nil && s.title.MatchString(p.title()) && !shellLike.MatchString(p.comm) {
			return s
		}
	}
	return nil
}

// shellLike are programs that may have the name of another one in their arguments.
var shellLike = regexp.MustCompile(`^(?:sh|bash|dash|ash|zsh|tini|dumb-init|s6-.*|su|sudo|grep|docker.*|containerd.*|runc|tail|vi|vim|nano|less)$`)

// openServices reports services that other machines can reach and that answer whoever asks. Each is asked one harmless question, and only on the addresses of this host.
func (h *Host) openServices(ctx context.Context, r *result) error {
	procs, err := h.procs()
	if err != nil {
		return err
	}
	byID := h.containers(procs)
	kinds := map[int]*service{}
	for i := range procs {
		kinds[procs[i].pid] = serviceOf(&procs[i])
	}
	seen := map[string]bool{}
	for i := range procs {
		p := &procs[i]
		s := kinds[p.pid]
		if s == nil || kinds[p.ppid] == s && procs[i].container != "" && s.title == nil {
			continue
		}
		h.pace()
		d := &database{process: *p, engine: s.name, where: byID[p.container], pids: []int{p.pid}}
		if d.listen, err = h.listening(p.pid); err != nil {
			if gone(err) {
				continue
			}
			return fmt.Errorf("sockets of %s: %w", d, err)
		}
		if len(s.ports) > 0 {
			d.listen = onPorts(d.listen, s.ports)
		}
		if len(d.listen) == 0 || seen[d.String()] {
			continue
		}
		outside, inside, sure := h.reach(d, byID)
		auth := unknown
		for _, a := range inside {
			if h.askService(ctx, s, a.String()) == lets {
				auth = lets
				break
			}
		}
		state, what := sensorevent.StateServiceOpen, "shows what it knows to everybody"
		if s.control {
			state, what = sensorevent.StateServiceControl, "does what everybody says"
		}
		switch {
		case auth == lets:
			seen[d.String()] = true
			r.add(state, d.String(), "", "%s accepts connections on %s, asks for no password and %s", d, join(outside), what)
		case len(outside) > 0:
			r.note("%s accepts connections on %s and did not let the sensor in", d, join(outside))
		case !sure:
			r.note("which ports of %s are published is not known, because only Docker writes that down", d)
		}
	}
	return nil
}

func (h *Host) askService(ctx context.Context, s *service, addr string) answer {
	if h.Ask != nil {
		return h.Ask(ctx, s.name, addr)
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	scheme := "http"
	if s.tls {
		scheme = "https"
	}
	switch code, body := ask(ctx, s, scheme+"://"+addr+s.path); {
	case code == 0:
		return unknown
	case code == http.StatusOK && strings.Contains(body, s.lets):
		return lets
	}
	return asks
}

// serviceClient does not look at certificates: they say nothing about whether a password is asked for, and no secret is sent.
var serviceClient = &http.Client{Transport: &http.Transport{DisableKeepAlives: true, Proxy: nil, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}, //nolint:gosec // see above
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func ask(ctx context.Context, s *service, url string) (int, string) {
	method, body := http.MethodGet, io.Reader(nil)
	if s.body != "" {
		method, body = http.MethodPost, strings.NewReader(s.body)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return 0, ""
	}
	res, err := serviceClient.Do(req)
	if err != nil {
		return 0, ""
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	return res.StatusCode, string(b)
}

func onPorts(l []netip.AddrPort, ports []uint16) []netip.AddrPort {
	return slices.DeleteFunc(slices.Clone(l), func(a netip.AddrPort) bool { return !slices.Contains(ports, a.Port()) })
}

// guarded says whether the files only some programs may open are there.
func (h *Host) guarded(_ context.Context, r *result) error {
	var list []string
	if h.Guarded != nil {
		list = h.Guarded()
	}
	if len(list) == 0 {
		r.note("no files are named that only some programs may open")
		return nil
	}
	for _, p := range list {
		if _, err := lstat(h.abs(p)); gone(err) {
			r.note("%s is not there", p)
		} else {
			r.note("%s is watched", path.Clean(p))
		}
	}
	return nil
}
