// MSW handlers for the vulnerability endpoints (internal/api/vulnerabilities.go, docs/contracts/api.md
// "Vulnerabilities"): three advisories over the mock fleet, one of them without a fix, plus the catalog
// status that tells an empty list apart from a feed that never synced.
import { http, HttpResponse, type HttpResponseResolver } from "msw";
import type { ServicePackage, ServiceVuln, VulnFinding, VulnGroup, VulnWaiting, VulnWork } from "@/api/vulnerabilities";
import { authenticate } from "./account";
import { formatTs, HOST_IDS } from "./fixtures";
import { pageOf } from "./list";

const API = "*/api/v1";

function authed(resolver: HttpResponseResolver): HttpResponseResolver {
  return (info) => {
    const ctx = authenticate(info.request);
    if (ctx instanceof Response) return ctx;
    return resolver(info);
  };
}

const now = Date.now();

const FINDINGS: VulnFinding[] = [
  {
    host_id: HOST_IDS.web,
    host_name: "web-1.shop.internal",
    vuln_id: "DSA-5600-1",
    cve: "CVE-2026-0001",
    severity: "critical",
    score: 9.8,
    ecosystem: "Debian:12",
    package: "libexample",
    version: "1.2.3-4+deb12u1",
    fixed_in: "1.2.3-4+deb12u2",
    summary: "buffer overflow in libexample",
    first_seen: formatTs(now - 6 * 86_400_000),
    last_seen: formatTs(now - 3_600_000),
    exploited: "yes",
    exploited_since: "2026-11-03",
    ransomware: true,
    epss: 0.9711,
    epss_percentile: 0.998,
    running: "yes",
    exposed: "yes",
    evidence: "/usr/sbin/exampled → 0.0.0.0:8443/tcp",
  },
  {
    host_id: HOST_IDS.db,
    host_name: "db-1.shop.internal",
    vuln_id: "DSA-5600-1",
    cve: "CVE-2026-0001",
    severity: "critical",
    score: 9.8,
    ecosystem: "Debian:12",
    package: "libexample",
    version: "1.2.3-4+deb12u1",
    fixed_in: "1.2.3-4+deb12u2",
    summary: "buffer overflow in libexample",
    first_seen: formatTs(now - 6 * 86_400_000),
    last_seen: formatTs(now - 3_600_000),
    exploited: "yes",
    exploited_since: "2026-11-03",
    ransomware: true,
    epss: 0.9711,
    epss_percentile: 0.998,
    running: "unknown",
    exposed: "unknown",
    evidence: "",
  },
  {
    host_id: HOST_IDS.web,
    host_name: "web-1.shop.internal",
    vuln_id: "CVE-2026-0042",
    cve: "CVE-2026-0042",
    severity: "high",
    score: 7.5,
    ecosystem: "Debian:12",
    package: "openssl",
    packages: ["libssl3", "openssl"],
    fix_state: "none",
    subscription: "",
    subscription_fix: "",
    version: "3.0.11-1~deb12u2",
    // No fixed version yet: the case a person cannot resolve by upgrading.
    fixed_in: "",
    summary: "denial of service in the TLS handshake",
    first_seen: formatTs(now - 2 * 86_400_000),
    last_seen: formatTs(now - 3_600_000),
    exploited: "no",
    exploited_since: null,
    ransomware: false,
    epss: 0.0004,
    epss_percentile: 0.12,
    running: "unknown",
    exposed: "unknown",
    evidence: "",
  },
  {
    host_id: HOST_IDS.web,
    host_name: "web-1.shop.internal",
    vuln_id: "CVE-2026-0100",
    cve: "CVE-2026-0100",
    severity: "medium",
    score: 5.3,
    ecosystem: "Debian:12",
    package: "curl",
    version: "7.88.1-10+deb12u4",
    fixed_in: "7.88.1-10+deb12u5",
    summary: "information disclosure in cookie handling",
    first_seen: formatTs(now - 86_400_000),
    last_seen: formatTs(now - 3_600_000),
    exploited: "unknown",
    exploited_since: null,
    ransomware: false,
    epss: null,
    epss_percentile: null,
    running: "unknown",
    exposed: "unknown",
    evidence: "",
  },
];

function groups(severity?: string): VulnGroup[] {
  const byVuln = new Map<string, VulnGroup>();
  for (const f of FINDINGS) {
    if (severity && f.severity !== severity) continue;
    const g = byVuln.get(f.vuln_id);
    if (g) {
      g.hosts += 1;
      // The findings are listed worst first, so what the group says already is the worst of them.
      if (f.running === "yes") g.running_hosts = (g.running_hosts ?? 0) + 1;
      if (f.exposed === "yes") g.exposed_hosts = (g.exposed_hosts ?? 0) + 1;
      if (!g.packages.includes(f.package)) g.packages.push(f.package);
      continue;
    }
    byVuln.set(f.vuln_id, {
      vuln_id: f.vuln_id,
      cve: f.cve,
      severity: f.severity,
      score: f.score,
      summary: f.summary,
      hosts: 1,
      packages: [f.package],
      first_seen: f.first_seen,
      last_seen: f.last_seen,
      exploited: f.exploited,
      exploited_since: f.exploited_since,
      ransomware: f.ransomware,
      epss: f.epss,
      epss_percentile: f.epss_percentile,
      running: f.running,
      exposed: f.exposed,
      running_hosts: f.running === "yes" ? 1 : 0,
      exposed_hosts: f.exposed === "yes" ? 1 : 0,
    });
  }
  return [...byVuln.values()];
}

const SEVERITY_RANK: Record<string, number> = { critical: 0, high: 1, medium: 2, low: 3 };
const ANSWER_RANK: Record<string, number> = { yes: 0, unknown: 1, no: 2 };
// As priorityOf of the server: exploited, running, exposed, severity, EPSS.
const priority = (v: Pick<VulnGroup, "exploited" | "running" | "exposed" | "severity" | "epss">) =>
  ANSWER_RANK[v.exploited ?? "unknown"]! * 1000 + ANSWER_RANK[v.running ?? "unknown"]! * 100 + ANSWER_RANK[v.exposed ?? "unknown"]! * 10 + (SEVERITY_RANK[v.severity] ?? 4) + 0.9 * (1 - (v.epss ?? 0));

const findingPage = (url: URL, findings: VulnFinding[]) =>
  pageOf(url, findings, {
    priority, epss: (f) => f.epss, severity: (f) => SEVERITY_RANK[f.severity] ?? 4, score: (f) => f.score, advisory: (f) => f.vuln_id, package: (f) => f.package, host: (f) => f.host_name || f.host_id, version: (f) => f.version, ecosystem: (f) => f.ecosystem,
  }, { sort: "priority", asc: ["priority", "severity", "advisory", "package", "host", "version", "ecosystem"] });

const appVuln = (v: Partial<ServiceVuln> & Pick<ServiceVuln, "package" | "vuln_id" | "severity">): ServiceVuln => ({
  service: "checkout", namespace: "shop", environment: "production", ecosystem: "npm", versions: ["1.0.0"], fixed_in: "1.0.1", hosts: 2, loaded: "yes", cve: "", score: 0,
  summary: "", first_seen: formatTs(now - 9 * 86_400_000), last_seen: formatTs(now - 1_800_000), exploited: "no", exploited_since: null, ransomware: false, epss: null, epss_percentile: null, ...v,
});
const APP_VULNS: ServiceVuln[] = [
  appVuln({ package: "lodash", versions: ["4.17.15", "4.17.20"], fixed_in: "4.17.21", vuln_id: "GHSA-35jh-r3h4-6jhm", cve: "CVE-2021-23337", severity: "high", score: 7.2, summary: "Command Injection in lodash", epss: 0.012, epss_percentile: 0.6 }),
  appVuln({ package: "left-<b>pad</b>", fixed_in: "", vuln_id: "GHSA-aaaa-bbbb-cccc", severity: "none", loaded: "unknown" }),
  appVuln({ service: "payments", ecosystem: "Go", package: "golang.org/x/net", versions: ["v0.20.0"], fixed_in: "0.23.0", vuln_id: "GHSA-4v7x-pqxf-cx7m", cve: "CVE-2023-45288", severity: "medium", score: 5.3, exploited: "yes", exploited_since: "2026-10-01" }),
];
const PACKAGES: ServicePackage[] = [
  { ecosystem: "npm", name: "express", versions: ["4.21.2"], loaded: "yes", hosts: 2, vulnerabilities: 0, severity: "" },
  { ecosystem: "npm", name: "lodash", versions: ["4.17.15", "4.17.20"], loaded: "yes", hosts: 2, vulnerabilities: 1, severity: "high" },
];

// The work to do (internal/api/vulnerability_work.go): every action once, and the groups that are only counted.
const workRow = (w: Partial<VulnWork> & Pick<VulnWork, "id" | "action" | "reason" | "package">): VulnWork => ({
  ecosystem: "Ubuntu:24.04", version_from: "", version_to: "", subscription: "", hosts: 1, host_names: ["web-1.shop.internal"], host_id: w.hosts ? "" : HOST_IDS.web, vulnerabilities: 1, critical: 0, high: 0,
  exploited: 0, running: "unknown", exposed: "unknown", first_seen: formatTs(now - 6 * 86_400_000), commands: [], ...w,
});
const FLEET = ["db-1.shop.internal", "web-1.shop.internal", "worker-1.shop.internal"];
const WORK: VulnWork[] = [
  workRow({ id: "w-reboot", action: "reboot", reason: "exploited", package: "kernel", version_from: "6.8.0-45-generic", version_to: "6.8.0-51-generic", vulnerabilities: 312, critical: 4, high: 120, exploited: 1, running: "yes", commands: ["sudo reboot"] }),
  workRow({ id: "w-ssh", action: "update", reason: "exposed", package: "openssh", version_from: "1:9.6p1-3ubuntu13.4", version_to: "1:9.6p1-3ubuntu13.8", hosts: 3, host_names: FLEET, vulnerabilities: 2, high: 1, running: "yes", exposed: "yes", commands: ["sudo apt-get update && sudo apt-get install --only-upgrade openssh-client openssh-server"] }),
  workRow({ id: "w-ssl", action: "update", reason: "critical", package: "openssl", version_from: "3.0.13-0ubuntu3.1", version_to: "3.0.13-0ubuntu3.5", hosts: 3, host_names: FLEET, vulnerabilities: 11, critical: 1, high: 4, commands: ["sudo apt-get update && sudo apt-get install --only-upgrade libssl3t64 openssl"] }),
  workRow({ id: "w-kernel", action: "update_reboot", reason: "high", package: "kernel", host_names: ["db-1.shop.internal"], host_id: HOST_IDS.db, version_from: "6.8.0-45-generic", version_to: "6.8.0-51.52", vulnerabilities: 290, high: 88, running: "yes", commands: ["sudo apt-get update && sudo apt-get upgrade --with-new-pkgs", "sudo reboot"] }),
  workRow({ id: "w-mesa", action: "remove", reason: "high", package: "mesa", packages: ["libglapi-mesa"], dropped_in: "25.2.8-0ubuntu0.24.04.4", version_from: "24.2.8-1ubuntu1~24.04.1", vulnerabilities: 3, high: 2, commands: ["apt-get -s remove libglapi-mesa", "sudo apt-get remove libglapi-mesa"] }),
  workRow({ id: "w-curl", action: "update", reason: "high", package: "curl", packages: ["curl", "libcurl4t64"],
    notes: [
      { reason: "held", packages: ["curl"], hosts: 1, version: "", commands: [] },
      { reason: "check", packages: [], hosts: 0, version: "", commands: ["apt-cache policy curl libcurl4t64"] },
    ], version_from: "8.5.0-2ubuntu10.1", version_to: "8.5.0-2ubuntu10.6", hosts: 2, host_names: FLEET.slice(0, 2), vulnerabilities: 6, high: 1, commands: ["sudo apt-get update && sudo apt-get install --only-upgrade curl libcurl4t64"] }),
];
const WAITING: Record<VulnWaiting, { vulnerabilities: number; rows: VulnWork[] }> = {
  no_fix: { vulnerabilities: 14_210, rows: [workRow({ id: "w-nofix", action: "no_fix", reason: "critical", package: "linux", hosts: 3, host_names: FLEET, vulnerabilities: 14_198, critical: 3, high: 900, running: "yes" }), workRow({ id: "w-nofix-2", action: "no_fix", reason: "medium", package: "ffmpeg", vulnerabilities: 12 })] },
  subscription: { vulnerabilities: 1_120, rows: [workRow({ id: "w-pro", action: "subscription", reason: "high", package: "imagemagick", subscription: "Ubuntu Pro", version_to: "8:6.9.12.98+dfsg1-5.2ubuntu0.1~esm3", vulnerabilities: 1_120, high: 90 })] },
  old_kernels: { vulnerabilities: 980, rows: [workRow({ id: "w-old", action: "remove_kernel", reason: "high", package: "kernel", host_names: ["worker-1.shop.internal"], host_id: HOST_IDS.worker, vulnerabilities: 980, high: 210, running: "no", exposed: "no", commands: ["sudo apt-get autoremove --purge"] })] },
  low: { vulnerabilities: 330, rows: [workRow({ id: "w-low", action: "update", reason: "medium", package: "vim", version_from: "2:9.1.0016-1ubuntu7.1", version_to: "2:9.1.0016-1ubuntu7.8", hosts: 3, host_names: FLEET, vulnerabilities: 330, commands: ["sudo apt-get update && sudo apt-get install --only-upgrade vim vim-common"] })] },
};
const COVERAGE = {
  covered: 3, partial: 1, not_covered: 2,
  gaps: [
    { status: "not_covered", reason: "unsupported_os", release: "", os_name: "Windows Server 2022", hosts: 2 },
    { status: "partial", reason: "old_agent", release: "Debian:12", os_name: "Debian GNU/Linux 12 (bookworm)", hosts: 1 },
  ],
};

export const vulnerabilityHandlers = [
  http.get(`${API}/vulnerabilities/work`, authed(({ request }) => {
    const p = new URL(request.url).searchParams;
    const waiting = p.get("waiting") as VulnWaiting | null;
    const rows = waiting ? WAITING[waiting].rows : WORK;
    const offset = Number(p.get("offset") ?? 0);
    const page = rows.slice(offset, offset + Number(p.get("limit") ?? 500));
    return HttpResponse.json({ work: page, total: rows.length, has_more: offset + page.length < rows.length, coverage: COVERAGE,
      waiting: Object.fromEntries(Object.entries(WAITING).map(([k, v]) => [k, { work: v.rows.length, vulnerabilities: v.vulnerabilities }])) });
  })),
  http.get(`${API}/vulnerabilities/work/:id`, authed(({ params }) => {
    const w = [...WORK, ...Object.values(WAITING).flatMap((x) => x.rows)].find((x) => x.id === params.id);
    if (!w) return HttpResponse.json({ error: { code: "not_found", message: "nothing is open here any more" } }, { status: 404 });
    const evidence = w.package === "openssh" ? "/usr/sbin/sshd → 0.0.0.0:22/tcp" : w.package === "kernel" && w.running === "yes" ? `kernel ${w.version_from}` : "";
    const ids: Record<string, string> = { "web-1.shop.internal": HOST_IDS.web, "db-1.shop.internal": HOST_IDS.db, "worker-1.shop.internal": HOST_IDS.worker };
    return HttpResponse.json({ work: w,
      hosts: w.host_names.map((n) => ({ host_id: ids[n], host_name: n, version: w.package === "kernel" ? "6.8.0-45.45" : w.version_from, fixed_in: w.version_to, vulnerabilities: w.vulnerabilities, running: w.running, exposed: w.exposed, evidence })),
      vulnerabilities: Array.from({ length: Math.min(w.vulnerabilities, 100) }, (_, i) => ({
        vuln_id: `UBUNTU-CVE-2026-${1000 + i}`, cve: `CVE-2026-${1000 + i}`, severity: i < w.critical ? "critical" : i < w.critical + w.high ? "high" : "medium", score: i < w.critical ? 9.8 : i < w.critical + w.high ? 7.5 : 5.3,
        summary: `a flaw in ${w.package}`, hosts: w.hosts, exploited: i < w.exploited ? "yes" : "no", exploited_since: i < w.exploited ? "2026-11-03" : null, ransomware: false, epss: 0.01, epss_percentile: 0.5, running: w.running, exposed: w.exposed })) });
  })),
  http.get(`${API}/service-vulnerabilities`, authed(({ request }) => {
    const url = new URL(request.url);
    const p = url.searchParams;
    const scoped = APP_VULNS.filter((v) => (["service", "namespace", "environment"] as const).every((k) => !p.has(k) || v[k] === p.get(k)));
    const counts: Record<string, number> = { critical: 0, high: 0, medium: 0, low: 0, none: 0 };
    for (const v of scoped) counts[v.severity]! += 1;
    const list = pageOf(url, scoped.filter((v) => !p.get("severity") || v.severity === p.get("severity")), {
      priority: (v) => priority({ ...v, running: v.loaded as "yes", exposed: "unknown" }), severity: (v) => SEVERITY_RANK[v.severity] ?? 4, score: (v) => v.score, epss: (v) => v.epss, package: (v) => v.package, service: (v) => v.service, first_seen: (v) => v.first_seen,
    }, { sort: "priority", asc: ["priority", "severity", "package", "service"] });
    return HttpResponse.json({ findings: list.rows, severity_counts: counts, has_more: list.has_more });
  })),
  http.get(`${API}/apm/services/:service/packages`, authed(({ params, request }) => {
    const url = new URL(request.url);
    const mine = params.service === "checkout";
    const text = (url.searchParams.get("q") ?? "").toLowerCase();
    const list = pageOf(url, mine ? PACKAGES.filter((x) => x.name.includes(text)) : [], { name: (x) => x.name, ecosystem: (x) => x.ecosystem, hosts: (x) => x.hosts }, { sort: "name", asc: ["name", "ecosystem"] });
    return HttpResponse.json({
      service_name: params.service, packages: list.rows, has_more: list.has_more,
      reports: mine ? [{ host_id: HOST_IDS.web, environment: "production", ecosystem: "npm", service_version: "1.5.0", runtime: "nodejs 22.11.0", reported_at: formatTs(now - 7_200_000), packages: 2, truncated: false, matched: true }] : [],
    });
  })),
  http.get(`${API}/vulnerabilities`, authed(({ request }) => {
    const url = new URL(request.url);
    const severity = url.searchParams.get("severity") ?? undefined;
    const text = (url.searchParams.get("q") ?? "").toLowerCase();
    const found = groups(severity).filter((g) => [g.vuln_id, g.cve, ...g.packages].some((x) => x.toLowerCase().includes(text)));
    const list = pageOf(url, found.sort((a, b) => b.hosts - a.hosts), {
      priority, epss: (g) => g.epss, severity: (g) => SEVERITY_RANK[g.severity] ?? 4, advisory: (g) => g.vuln_id, score: (g) => g.score, hosts: (g) => g.hosts,
    }, { sort: "priority", asc: ["priority", "severity", "advisory"] });
    const counts: Record<string, number> = { critical: 0, high: 0, medium: 0, low: 0, none: 0 };
    for (const g of groups()) counts[g.severity] = (counts[g.severity] ?? 0) + 1;
    return HttpResponse.json({ vulnerabilities: list.rows, has_more: list.has_more, severity_counts: counts,
      coverage: COVERAGE });
  })),
  http.get(`${API}/vulnerabilities/catalog/status`, authed(() =>
    HttpResponse.json({
      vulnerabilities: 61_234,
      affected_ranges: 98_211,
      ecosystems: 2,
      last_synced_at: formatTs(now - 4 * 3_600_000),
      sources: [
        { source: "osv", ecosystem: "Debian:12", synced_at: formatTs(now - 4 * 3_600_000), count: 41_022, error: "" },
        { source: "osv", ecosystem: "Ubuntu:22.04", synced_at: formatTs(now - 4 * 3_600_000), count: 20_212, error: "" },
      ],
      feeds: [
        { source: "kev", synced_at: formatTs(now - 3_600_000), succeeded_at: formatTs(now - 4 * 3_600_000), count: 1883, error: "download kev: HTTP 503 Service Unavailable" },
        { source: "epss", synced_at: formatTs(now - 4 * 3_600_000), succeeded_at: formatTs(now - 4 * 3_600_000), count: 41_377, error: "" },
      ],
    }),
  )),
  http.get(`${API}/vulnerabilities/:id`, authed(({ params, request }) => {
    const findings = FINDINGS.filter((f) => f.vuln_id === params.id);
    if (findings.length === 0) {
      return HttpResponse.json({ error: { code: "not_found", message: "no open finding for this advisory" } }, { status: 404 });
    }
    const list = findingPage(new URL(request.url), findings);
    const first = findings[0]!;
    return HttpResponse.json({
      vuln_id: params.id,
      findings: list.rows,
      has_more: list.has_more,
      advisory: { cve: first.cve, severity: first.severity, score: first.score, summary: first.summary, findings: findings.length, without_fix: findings.filter((f) => !f.fixed_in).length,
        exploited: first.exploited, exploited_since: first.exploited_since, ransomware: first.ransomware, epss: first.epss, epss_percentile: first.epss_percentile, running: first.running, exposed: first.exposed },
    });
  })),
  http.get(`${API}/hosts/:hostId/vulnerabilities`, authed(({ params, request }) => {
    const list = findingPage(new URL(request.url), FINDINGS.filter((f) => f.host_id === params.hostId));
    return HttpResponse.json({ host_id: params.hostId, findings: list.rows, has_more: list.has_more,
      coverage: { status: "covered", reason: "", release: "Debian:12", os_name: "Debian GNU/Linux 12 (bookworm)", packages: 412, checked_at: formatTs(now - 3_600_000) } });
  })),
];
