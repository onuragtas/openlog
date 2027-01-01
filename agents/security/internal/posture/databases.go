package posture

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// answer says whether a database lets somebody in who gives no password.
type answer int

const (
	unknown answer = iota
	asks           // it asks for a password, or refuses everybody from outside
	lets           // it does not
)

// database is a running database server.
type database struct {
	process
	engine string
	where  *container // nil = on the host itself
	// pids are the process and its children of the same kind: some leave listening to a child.
	pids   []int
	listen []netip.AddrPort
}

func (d *database) String() string {
	if d.where != nil {
		return d.engine + " in container " + d.where.name
	}
	return d.engine
}

// engineOf names the database a process is, "" for anything else.
func engineOf(p *process) string {
	switch p.comm {
	case "redis-server":
		return "Redis"
	case "valkey-server":
		return "Valkey"
	case "mongod":
		return "MongoDB"
	case "postgres", "postmaster":
		return "PostgreSQL"
	case "mysqld":
		return "MySQL"
	case "mariadbd":
		return "MariaDB"
	case "memcached":
		return "Memcached"
	case "clickhouse-serv", "clickhouse", "clickhouse-server":
		if t := p.title(); strings.Contains(t, "clickhouse-server") || strings.Contains(t, " server") {
			return "ClickHouse"
		}
	case "java":
		if t := p.title(); strings.Contains(t, "org.elasticsearch.bootstrap.") || strings.Contains(t, "org.elasticsearch.server/") {
			return "Elasticsearch"
		} else if strings.Contains(t, "org.opensearch.bootstrap.") {
			return "OpenSearch"
		}
	}
	return ""
}

// servers lists the databases that run.
func (h *Host) servers(procs []process, byID map[string]*container) []database {
	engines, children := map[int]string{}, map[int][]int{}
	for i := range procs {
		engines[procs[i].pid] = engineOf(&procs[i])
	}
	var out []database
	for i := range procs {
		p := &procs[i]
		switch e := engines[p.pid]; {
		case e == "":
		case engines[p.ppid] == e: // PostgreSQL has a process for each connection
			if len(children[p.ppid]) < 20 {
				children[p.ppid] = append(children[p.ppid], p.pid)
			}
		default:
			out = append(out, database{process: *p, engine: e, where: byID[p.container]})
		}
	}
	for i := range out {
		out[i].pids = append([]int{out[i].pid}, children[out[i].pid]...)
	}
	return out
}

// databases reports databases that other machines can reach and that ask for no password. One that only this host or its containers can reach is a note: that is how
// most of them are installed, and who is on the host already has other ways.
func (h *Host) databases(ctx context.Context, r *result) error {
	procs, err := h.procs()
	if err != nil {
		return err
	}
	byID := h.containers(procs)
	list := h.servers(procs, byID)
	// Two servers of one kind on the host differ in their port.
	same := map[string]int{}
	for i := range list {
		same[list[i].String()]++
	}
	for i := range list {
		h.pace()
		d := &list[i]
		object := d.String()
		if d.listen, err = h.listening(d.pids...); err != nil {
			if gone(err) {
				continue // it has ended
			}
			return fmt.Errorf("sockets of %s: %w", object, err)
		}
		if same[object] > 1 && len(d.listen) > 0 {
			object += " on port " + strconv.Itoa(int(d.listen[0].Port()))
		}
		outside, inside, sure := h.reach(d, byID)
		auth := h.auth(ctx, d, inside)
		switch {
		case len(outside) > 0 && auth == lets:
			r.add(sensorevent.StateDatabaseExposed, object, "", "%s accepts connections on %s and asks for no password%s", d, join(outside), h.because(d))
		case len(outside) > 0 && auth == unknown:
			h.keep(r, sensorevent.CheckDatabases, sensorevent.StateDatabaseExposed, object)
			h.keep(r, sensorevent.CheckDatabases, sensorevent.StateDatabaseReachable, object)
			r.note("%s accepts connections on %s; whether it asks for a password could not be found out", d, join(outside))
		case len(outside) > 0:
			r.add(sensorevent.StateDatabaseReachable, object, "", "%s accepts connections on %s. It asks for a password, so whoever reaches the address can try some", d, join(outside))
		case auth == lets && !sure:
			r.note("%s asks for no password; which of its ports are published is not known, because only Docker writes that down", d)
		case auth == lets:
			r.note("%s asks for no password, and only this host and its containers can reach it; not reported", d)
		}
	}
	return nil
}

func join(l []netip.AddrPort) string {
	s := make([]string, len(l))
	for i, a := range l {
		s[i] = a.String()
	}
	return strings.Join(s, ", ")
}

// reach returns the addresses of the host other machines reach the server on, and the addresses behind them that this host can ask. sure is false when a runtime does
// not say which ports it publishes.
func (h *Host) reach(d *database, byID map[string]*container) (outside, inside []netip.AddrPort, sure bool) {
	if d.where == nil || h.sameNetwork(d.pid, 1) {
		own, known := h.address(1)
		for _, a := range d.listen {
			ip := a.Addr()
			if !h.open(ip) {
				continue
			}
			outside = append(outside, a)
			// Asked on an address that is not a loopback one: Redis and others answer those differently.
			if ip.IsUnspecified() {
				if !known {
					continue
				}
				ip = own
			}
			inside = append(inside, netip.AddrPortFrom(ip, a.Port()))
		}
		return outside, inside, true
	}
	own, known := h.address(d.pid)
	sure = false
	for _, c := range byID { // a container can use the network of another one, which then publishes its ports
		if c != d.where && !h.sameNetwork(c.pid, d.pid) {
			continue
		}
		sure = sure || c.portsKnown
		for _, a := range d.listen {
			if a.Addr().IsLoopback() {
				continue
			}
			found := false
			for _, p := range c.ports[a.Port()] {
				if h.open(p.Addr()) && !slices.Contains(outside, p) {
					outside, found = append(outside, p), true
				}
			}
			if found && known {
				inside = append(inside, netip.AddrPortFrom(own, a.Port()))
			}
		}
	}
	slices.SortFunc(outside, netip.AddrPort.Compare)
	return outside, inside, sure
}

func (h *Host) sameNetwork(a, b int) bool {
	ns := func(pid int) string {
		l, _ := os.Readlink(h.abs(path.Join("/proc", strconv.Itoa(pid), "ns/net")))
		return l
	}
	x := ns(a)
	return x != "" && x == ns(b)
}

// auth finds out whether the server asks for a password: from its configuration where that says so, and by asking it where it does not.
func (h *Host) auth(ctx context.Context, d *database, ask []netip.AddrPort) answer {
	switch d.engine {
	case "MongoDB":
		return h.mongo(d)
	case "PostgreSQL":
		return h.postgres(d)
	case "MySQL", "MariaDB":
		return h.mysql(d)
	}
	// Redis overwrites its command line, and its password may come from a file, from an access list or from CONFIG SET. The others have as many places. Each is asked what it
	// would tell anybody, and only on the addresses anybody can use.
	out := unknown
	for _, a := range ask {
		fn := h.Ask
		if fn == nil {
			fn = askServer
		}
		switch fn(ctx, d.engine, a.String()) {
		case lets:
			return lets
		case asks:
			out = asks
		}
	}
	return out
}

func (h *Host) because(d *database) string {
	switch d.engine {
	case "MongoDB":
		return " (authorization is not switched on)"
	case "PostgreSQL":
		return " (pg_hba.conf trusts connections from the network)"
	case "MySQL", "MariaDB":
		return " (it was set up with an empty root password, or runs with skip-grant-tables)"
	}
	return ""
}

// ---- questions ----

const askTimeout = 3 * time.Second

// askServer asks a server the smallest question it only answers to those it lets in. No credentials are tried.
func askServer(ctx context.Context, engine, addr string) answer {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	switch engine {
	case "Redis", "Valkey":
		switch s := askLine(ctx, addr, "PING\r\n"); {
		case strings.HasPrefix(s, "+PONG"):
			return lets
		case strings.HasPrefix(s, "-NOAUTH"), strings.HasPrefix(s, "-DENIED"), strings.HasPrefix(s, "-NOPERM"):
			return asks // -DENIED: protected mode refuses everybody from outside
		}
	case "Memcached":
		switch s := askLine(ctx, addr, "version\r\n"); {
		case strings.HasPrefix(s, "VERSION"):
			return lets
		case strings.Contains(s, "unauthenticated"):
			return asks
		}
	case "Elasticsearch", "OpenSearch":
		code, body := askHTTP(ctx, "http://"+addr+"/")
		switch {
		case code == http.StatusOK && strings.Contains(body, `"cluster_name"`):
			return lets
		case code == http.StatusUnauthorized, code == http.StatusForbidden:
			return asks
		}
	case "ClickHouse":
		code, body := askHTTP(ctx, "http://"+addr+"/?query=SELECT%201")
		switch {
		case code == http.StatusOK && strings.TrimSpace(body) == "1":
			return lets
		case strings.Contains(body, "REQUIRED_PASSWORD"), strings.Contains(body, "AUTHENTICATION_FAILED"), code == http.StatusUnauthorized, code == http.StatusForbidden:
			return asks
		}
	}
	return unknown
}

func askLine(ctx context.Context, addr, question string) string {
	var dialer net.Dialer
	c, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return ""
	}
	defer c.Close()
	if t, ok := ctx.Deadline(); ok {
		_ = c.SetDeadline(t)
	}
	if _, err := io.WriteString(c, question); err != nil {
		return ""
	}
	b := make([]byte, 200)
	n, _ := c.Read(b)
	return string(b[:n])
}

var askClient = &http.Client{Transport: &http.Transport{DisableKeepAlives: true, Proxy: nil},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func askHTTP(ctx context.Context, url string) (int, string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, ""
	}
	res, err := askClient.Do(req)
	if err != nil {
		return 0, ""
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	return res.StatusCode, string(b)
}

// ---- configuration ----

// option returns the value of --name=x, --name x or -name x.
func option(args []string, names ...string) (string, bool) {
	for i, a := range args {
		k, v, joined := strings.Cut(a, "=")
		if !slices.Contains(names, k) {
			continue
		}
		if joined {
			return v, true
		}
		if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
			return args[i+1], true
		}
		return "", true
	}
	return "", false
}

var mongoOldStyle = regexp.MustCompile(`(?m)^\s*(?:auth\s*=\s*true|keyFile\s*=\s*\S+)`)

func (h *Host) mongo(d *database) answer {
	args := d.args[1:]
	if _, ok := option(args, "--noauth"); ok {
		return lets
	}
	for _, o := range []string{"--auth", "--keyFile", "--clusterAuthMode"} {
		if _, ok := option(args, o); ok {
			return asks
		}
	}
	file, ok := option(args, "--config", "-f")
	if !ok || file == "" {
		return lets // nothing switches it on
	}
	b, err := readIn(h.procRoot(&d.process), file, maxConfig)
	if err != nil {
		return unknown
	}
	if mongoOldStyle.Match(b) {
		return asks
	}
	var cfg struct {
		Security struct {
			Authorization   string `yaml:"authorization"`
			KeyFile         string `yaml:"keyFile"`
			ClusterAuthMode string `yaml:"clusterAuthMode"`
		} `yaml:"security"`
	}
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		if strings.Contains(string(b), "=") && !strings.Contains(string(b), "security") {
			return lets // the old format, without auth
		}
		return unknown
	}
	if s := cfg.Security; s.Authorization == "enabled" || s.KeyFile != "" || s.ClusterAuthMode != "" {
		return asks
	}
	return lets
}

var pgSetting = regexp.MustCompile(`(?mi)^\s*hba_file\s*=?\s*'?([^'#\s]+)`)

// postgres reads which connections from the network are let in without a password. Lines are tried in order, and the first that fits a connection decides.
func (h *Host) postgres(d *database) answer {
	root := h.procRoot(&d.process)
	dir, _ := option(d.args[1:], "-D", "--pgdata")
	config, hba := "", ""
	for i, a := range d.args {
		if a == "-c" && i+1 < len(d.args) {
			a = d.args[i+1]
		}
		a = strings.TrimPrefix(strings.TrimPrefix(a, "-c"), "--")
		if v, ok := strings.CutPrefix(a, "config_file="); ok {
			config = v
		} else if v, ok := strings.CutPrefix(a, "hba_file="); ok {
			hba = v
		}
	}
	if dir == "" {
		dir = h.environ(&d.process)["PGDATA"]
	}
	if config == "" && dir != "" {
		config = path.Join(dir, "postgresql.conf")
	}
	if hba == "" && config != "" {
		if b, err := readIn(root, config, maxConfig); err == nil {
			if m := pgSetting.FindAllSubmatch(b, -1); m != nil {
				hba = string(m[len(m)-1][1])
				if !path.IsAbs(hba) {
					hba = path.Join(dir, hba)
				}
			}
		}
	}
	if hba == "" {
		hba = path.Join(dir, "pg_hba.conf")
	}
	b, err := readIn(root, hba, maxConfig)
	if err != nil {
		return unknown
	}
	return pgTrusts(string(b))
}

func pgTrusts(hba string) answer {
	for l := range strings.Lines(hba) {
		l, _, _ = strings.Cut(l, "#")
		f := words(strings.TrimSpace(l))
		if len(f) < 5 || !strings.HasPrefix(f[0], "host") {
			continue // "local" is the socket; include files are rare and not followed
		}
		from, method := f[3], f[4]
		if a, err := netip.ParseAddr(from); err == nil && len(f) > 5 { // address and mask
			bits := 0
			if m, err := netip.ParseAddr(f[4]); err == nil {
				for _, x := range m.AsSlice() {
					for ; x&0x80 != 0; x <<= 1 {
						bits++
					}
				}
				from, method = netip.PrefixFrom(a, bits).String(), f[5]
			}
		}
		all := from == "all" || from == "0.0.0.0/0"
		if method != "trust" {
			if all && f[1] == "all" && f[2] == "all" {
				return asks // decides for everybody
			}
			continue
		}
		p, err := netip.ParsePrefix(from)
		switch {
		case all, from == "::/0", from == "samenet":
			return lets
		case from == "samehost":
		case err != nil: // a host name
		case p.Addr().IsLoopback() || p.IsSingleIP():
		default:
			return lets
		}
	}
	return asks
}

// mysql knows two ways to run without passwords that show from outside: skip-grant-tables, and the official image told to create root without one. Accounts without a
// password on a server that was set up in another way are not seen: that would need an account.
func (h *Host) mysql(d *database) answer {
	if _, ok := option(d.args[1:], "--skip-grant-tables", "--skip_grant_tables"); ok {
		return lets
	}
	root := h.procRoot(&d.process)
	for _, f := range []string{"/etc/my.cnf", "/etc/mysql/my.cnf", "/etc/my.cnf.d/*.cnf", "/etc/mysql/conf.d/*.cnf", "/etc/mysql/mysql.conf.d/*.cnf", "/etc/mysql/mariadb.conf.d/*.cnf"} {
		found, _ := filepath.Glob(filepath.Join(root+"/", f))
		for _, p := range found {
			rel, err := filepath.Rel(root+"/", p)
			if err != nil {
				continue
			}
			if b, err := readIn(root, rel, maxConfig); err == nil && skipGrants(string(b)) {
				return lets
			}
		}
	}
	if d.where == nil {
		return unknown
	}
	env := h.environ(&d.process)
	get := func(names ...string) string {
		for _, n := range names {
			for _, prefix := range []string{"MARIADB_", "MYSQL_"} {
				if v := env[prefix+n]; v != "" {
					return v
				}
			}
		}
		return ""
	}
	if get("ALLOW_EMPTY_PASSWORD", "ALLOW_EMPTY_ROOT_PASSWORD") == "" || get("ROOT_PASSWORD", "ROOT_PASSWORD_FILE", "RANDOM_ROOT_PASSWORD", "ROOT_PASSWORD_HASH") != "" {
		return asks
	}
	if from := get("ROOT_HOST"); from == "localhost" || strings.HasPrefix(from, "127.") {
		return asks
	}
	return lets
}

func skipGrants(s string) bool {
	section := ""
	for l := range strings.Lines(s) {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") {
			section = strings.Trim(l, "[] ")
			continue
		}
		k, v, _ := strings.Cut(l, "=")
		k, v = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(k)), "_", "-"), strings.ToLower(strings.TrimSpace(v))
		if k == "skip-grant-tables" && v != "0" && v != "off" && v != "false" && slices.Contains([]string{"mysqld", "mariadb", "mariadbd", "server"}, section) {
			return true
		}
	}
	return false
}
