import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import type { ReactElement } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import i18n from "@/i18n";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { HOST_IDS } from "@/mocks/fixtures";
import { server } from "@/mocks/server";
import { advisoryLabel, formatScore, packagesText, upgradeText, withoutFix } from "@/lib/vulnerabilities";
import { LibrariesTab } from "@/components/apm/LibrariesTab";
import { AppVulnerabilities } from "./AppVulnerabilities";
import { HostVulnerabilities } from "./HostVulnerabilities";
import { VulnerabilitiesList } from "./VulnerabilitiesList";
import { VulnerabilityDetail } from "./VulnerabilityDetail";
import { VulnerabilityWork } from "./VulnerabilityWork";

function renderWithClient(ui: ReactElement) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(<QueryClientProvider client={client}>{ui}</QueryClientProvider>);
}

afterEach(async () => {
  await i18n.changeLanguage("en");
});

const workProps = { onToggle: vi.fn(), onOpenHost: vi.fn(), onOpenVuln: vi.fn(), onAllVulns: vi.fn() };

describe("Vulnerability work", () => {
  it("lists what to do, with a command to copy, and counts the rest", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const onToggle = vi.fn();
    const ui = (open?: string) => <VulnerabilityWork {...workProps} onToggle={onToggle} open={open} />;
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const wrap = (el: ReactElement) => <QueryClientProvider client={client}>{el}</QueryClientProvider>;
    const { rerender } = render(wrap(ui()));
    const rows = await screen.findAllByTestId("work-row");
    expect(rows[0]).toHaveTextContent(/Exploited.*Reboot.*web-1.*6\.8\.0-51-generic.*312 CVEs/);
    expect(rows[3]).toHaveTextContent(/Update the kernel and reboot/);
    expect(screen.getByTestId("work-count")).toHaveTextContent("6 things to do now");
    // Hosts nobody could check stay in view, whatever else the list says.
    expect(screen.getByTestId("vuln-coverage-summary")).toBeInTheDocument();

    await user.click(within(rows[2]!).getByRole("button"));
    expect(onToggle).toHaveBeenCalledWith("w-ssl");
    rerender(wrap(ui("w-ssl")));
    expect(await screen.findByTestId("work-command")).toHaveTextContent("apt-get install --only-upgrade libssl3t64 openssl");
    await user.click(screen.getByRole("link", { name: "db-1.shop.internal" }));
    expect(workProps.onOpenHost).toHaveBeenCalledWith(HOST_IDS.db);

    await user.click(screen.getByRole("button", { name: /Old kernels\s*980/ }));
    expect(await screen.findByText("Remove old kernels")).toBeInTheDocument();
  });

  it("removes what the distribution no longer builds, and says why an update may change nothing", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const view = renderWithClient(<VulnerabilityWork {...workProps} open="w-mesa" />);
    const detail = await screen.findByTestId("work-detail");
    expect(screen.getByText("Remove libglapi-mesa")).toBeInTheDocument();
    expect(detail).toHaveTextContent("builds mesa 25.2.8-0ubuntu0.24.04.4 without libglapi-mesa, so the installed 24.2.8-1ubuntu1~24.04.1 never gets an update");
    expect(within(detail).getAllByTestId("work-command").map((c) => c.textContent)).toEqual(["apt-get -s remove libglapi-mesa", "sudo apt-get remove libglapi-mesa"]);
    expect(within(detail).queryByTestId("work-note")).not.toBeInTheDocument();
    view.unmount();

    renderWithClient(<VulnerabilityWork {...workProps} open="w-curl" />);
    const notes = await screen.findAllByTestId("work-note");
    expect(notes[0]).toHaveTextContent(/On 1 host · curl: on hold/);
    expect(notes[1]).toHaveTextContent(/^If nothing is upgraded.*apt-cache policy curl libcurl4t64/);
  });

  it("does not say that nothing is to do when hosts were not checked or the feed was never read", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const none = { work: 0, vulnerabilities: 0 };
    const answer = (coverage: object) =>
      http.get("*/api/v1/vulnerabilities/work", () => HttpResponse.json({ work: [], total: 0, has_more: false, waiting: { no_fix: { work: 3, vulnerabilities: 14210 }, subscription: none, old_kernels: none, low: none }, coverage: { covered: 0, partial: 0, not_covered: 0, gaps: [], ...coverage } }));
    const count = async (coverage: object) => {
      server.use(answer(coverage));
      const view = renderWithClient(<VulnerabilityWork {...workProps} />);
      const text = (await screen.findByTestId("work-count")).textContent;
      view.unmount();
      return text;
    };
    expect(await count({ covered: 4 })).toBe("Nothing to do now");
    expect(await count({ covered: 4, not_covered: 1 })).toBe("Nothing to do on the hosts that were checked");
    expect(await count({ not_covered: 2 })).toBe("Nobody has looked yet");
    server.use(http.get("*/api/v1/vulnerabilities/catalog/status", () => HttpResponse.json({ vulnerabilities: 0, affected_ranges: 0, ecosystems: 0, last_synced_at: null, sources: [], feeds: [] })));
    server.use(answer({ covered: 4 }));
    renderWithClient(<VulnerabilityWork {...workProps} />);
    await vi.waitFor(() => expect(screen.getByTestId("work-count")).toHaveTextContent("Nobody has looked yet"));
  });
});

describe("Vulnerabilities", () => {
  it("asks the server for another order and keeps the counters of the whole list", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    renderWithClient(<VulnerabilitiesList onOpen={vi.fn()} />);
    await screen.findAllByTestId("vulnerability-row");
    const scores = () => screen.getAllByTestId("vulnerability-row").map((r) => Number(within(r).getAllByRole("cell")[3]!.textContent));
    const total = screen.getByRole("button", { name: /^All/ }).textContent;

    await user.click(screen.getByRole("button", { name: "CVSS" }));
    await vi.waitFor(() => {
      const s = scores();
      expect(s).toEqual([...s].sort((a, b) => b - a));
    });
    expect(screen.getByRole("columnheader", { name: "CVSS" })).toHaveAttribute("aria-sort", "descending");
    expect(screen.getByRole("button", { name: /^All/ }).textContent).toBe(total);
  });

  it("groups the findings by advisory, what to fix first on top", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const onOpen = vi.fn();
    renderWithClient(<VulnerabilitiesList onOpen={onOpen} />);

    const list = await screen.findByTestId("vulnerabilities-list");
    const rows = within(list).getAllByTestId("vulnerability-row");
    expect(rows).toHaveLength(3);
    // The critical advisory is first and says how many hosts it affects — the number a person works down.
    expect(within(rows[0]!).getByText("DSA-5600-1 · CVE-2026-0001")).toBeInTheDocument();
    expect(within(rows[0]!).getByText("9.8")).toBeInTheDocument();
    expect(within(rows[0]!).getByText("2")).toBeInTheDocument();

    await user.click(within(rows[0]!).getByText("DSA-5600-1 · CVE-2026-0001"));
    expect(onOpen).toHaveBeenCalledWith(expect.objectContaining({ vuln_id: "DSA-5600-1" }));
  });

  it("says yes, no and unknown in different words, and how fresh the feeds are", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    renderWithClient(<VulnerabilitiesList onOpen={vi.fn()} />);
    const rows = await screen.findAllByTestId("vulnerability-row");
    const facts = rows.map((r) => within(r).getByTestId("vuln-priority").textContent);
    expect(facts[0]).toBe("ExploitedUsed by ransomwareRunningOpen to the network");
    // An advisory nobody can look up stands above one that is known not to be exploited, however severe that one is.
    expect(facts[1]).toBe("Exploited: unknownRunning: unknownNetwork port: unknown");
    expect(facts[2]).toBe("Not known exploitedRunning: unknownNetwork port: unknown");
    expect(within(rows[1]!).getByText("CVE-2026-0100")).toBeInTheDocument();
    expect(await screen.findByTestId("vuln-feeds")).toHaveTextContent(/last attempt failed: download kev: HTTP 503/);
  });

  it("says when the catalog was synced, so an empty list can be read", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    renderWithClient(<VulnerabilitiesList onOpen={vi.fn()} />);
    await screen.findByTestId("vulnerabilities-list");
    expect(screen.getByText(/Catalog synced/)).toBeInTheDocument();
  });

  it("shows the hosts of one advisory with what upgrading means", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    renderWithClient(<VulnerabilityDetail id="DSA-5600-1" />);

    const table = await screen.findByTestId("vulnerability-hosts");
    expect(within(table).getByText("web-1.shop.internal")).toBeInTheDocument();
    expect(within(table).getAllByText("1.2.3-4+deb12u1 → 1.2.3-4+deb12u2")).toHaveLength(2);
  });

  it("calls out an advisory with no fix", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    renderWithClient(<VulnerabilityDetail id="CVE-2026-0042" />);
    await screen.findByTestId("vulnerability-detail");
    expect(screen.getByText(/no fix for yet/)).toBeInTheDocument();
  });

  it("lists the findings of one host", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    renderWithClient(<HostVulnerabilities hostId={HOST_IDS.web} />);

    const table = await screen.findByTestId("host-vulnerabilities");
    expect(within(table).getByText("DSA-5600-1 · CVE-2026-0001")).toBeInTheDocument();
    expect(within(table).getByText("openssl")).toBeInTheDocument();
    // A finding without a fixed version shows the installed one alone rather than an empty arrow.
    expect(within(table).getByText("3.0.11-1~deb12u2")).toBeInTheDocument();
  });

  it("translates the severity labels", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    await i18n.changeLanguage("tr");
    renderWithClient(<VulnerabilitiesList onOpen={vi.fn()} />);
    const list = await screen.findByTestId("vulnerabilities-list");
    expect(within(list).getAllByText("Kritik").length).toBeGreaterThan(0);
    expect(within(list).getByText("Güvenlik duyurusu")).toBeInTheDocument();
  });
});

describe("coverage and fixes", () => {
  const serve = (body: Record<string, unknown>) => server.use(http.get("*/api/v1/hosts/:id/vulnerabilities", () => HttpResponse.json({ host_id: "h1", findings: [], has_more: false, ...body })));
  const coverage = (status: string, reason: string) => ({ status, reason, release: "", os_name: "Linux Mint 21", packages: 5, checked_at: "2026-12-31T10:00:00Z" });

  it.each([
    [{ coverage: coverage("not_covered", "unsupported_os") }, /Not covered\. The feed has no advisories for Linux Mint 21/, false],
    [{ coverage: coverage("not_covered", "not_checked") }, /has not been checked yet/, false],
    [{ coverage: coverage("partial", "old_agent") }, /Checked in part/, true],
  ])("never calls a host clean that nobody could check", async (body, text, saysEmpty) => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    serve(body);
    renderWithClient(<HostVulnerabilities hostId="h1" />);
    expect(await screen.findByTestId("vuln-coverage")).toHaveTextContent(text);
    expect(screen.queryByText("No vulnerable package on this host.") !== null).toBe(saysEmpty);
  });

  it("does not point to a version the host cannot install", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const f = { host_id: "h1", host_name: "h1", vuln_id: "UBUNTU-CVE-1", cve: "CVE-1", severity: "high", score: 7, ecosystem: "Ubuntu:22.04", package: "openssl", packages: ["libssl3", "openssl"], version: "3.0-1", fixed_in: "", fix_state: "subscription", subscription: "Ubuntu Pro", subscription_fix: "3.0-1+esm1", summary: "", first_seen: "", last_seen: "" };
    serve({ findings: [f, { ...f, vuln_id: "UBUNTU-CVE-2", cve: "CVE-2", fix_state: "wont_fix" }], coverage: coverage("covered", "") });
    const view = renderWithClient(<HostVulnerabilities hostId="h1" />);
    const table = await screen.findByTestId("host-vulnerabilities");
    expect(within(table).getByText("Fixed in 3.0-1+esm1 for Ubuntu Pro subscribers only")).toBeInTheDocument();
    expect(within(table).getByText("The distribution will not fix it")).toBeInTheDocument();
    expect(within(table).getAllByText("libssl3, openssl")).toHaveLength(2);
    expect(table).not.toHaveTextContent("→ 3.0-1+esm1");
    serve({ findings: [{ ...f, fix_state: "available", fixed_in: "3.0-2", blocked: "dropped", offered: "3.0-2" }, { ...f, vuln_id: "UBUNTU-CVE-2", fix_state: "available", fixed_in: "3.0-3", blocked: "not_offered", offered: "3.0-2" }], coverage: coverage("covered", "") });
    view.unmount();
    renderWithClient(<HostVulnerabilities hostId="h1" />);
    const second = await screen.findByTestId("host-vulnerabilities");
    expect(within(second).getByText("No longer built by the distribution: remove it")).toBeInTheDocument();
    expect(second).not.toHaveTextContent("→ 3.0-2");
    expect(within(second).getByText("The host's repositories only have 3.0-2")).toBeInTheDocument();
    expect(screen.queryByTestId("vuln-coverage")).not.toBeInTheDocument();
  });

  it("says how many hosts the list is not about", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    renderWithClient(<VulnerabilitiesList onOpen={vi.fn()} />);
    expect(await screen.findByTestId("vuln-coverage-summary")).toHaveTextContent(/Of 6 hosts, 2 are not covered and 1 are checked in part/);
  });
});

describe("the findings lists", () => {
  const finding = { host_id: "h1", host_name: "web-1", vuln_id: "CVE-1", cve: "CVE-1", severity: "low", score: 1, ecosystem: "Debian:12", package: "curl", version: "1.0", fixed_in: "1.1", summary: "the row's summary", first_seen: "", last_seen: "" };
  const advisory = { cve: "CVE-1", severity: "critical", score: 9.8, summary: "the advisory's summary", findings: 60, without_fix: 7 };

  it("sends a heading and Next of an advisory to the server, with a header that does not come from the rows", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const seen: URLSearchParams[] = [];
    server.use(
      http.get("*/api/v1/vulnerabilities/:id", ({ request }) => {
        const p = new URL(request.url).searchParams;
        seen.push(p);
        // Past the last page the server answers 200 with nothing in it, which must read as an empty page and not as "not found".
        return HttpResponse.json(p.get("offset") === "0" ? { vuln_id: "CVE-1", findings: [finding], advisory, has_more: true } : { vuln_id: "CVE-1", findings: [], advisory, has_more: false });
      }),
    );
    const last = () => seen[seen.length - 1]!;
    renderWithClient(<VulnerabilityDetail id="CVE-1" />);
    const table = await screen.findByTestId("vulnerability-hosts");
    expect(screen.getByText("the advisory's summary")).toBeInTheDocument();
    expect(screen.getByText("Critical")).toBeInTheDocument();
    expect(screen.getByText(/7 hosts run a version/)).toBeInTheDocument();
    expect(screen.queryByText("the row's summary")).not.toBeInTheDocument();

    await user.click(within(table).getByRole("button", { name: "Package" }));
    await waitFor(() => expect(last().get("sort")).toBe("package"));
    expect(last().get("dir")).toBe("asc");

    await user.click(screen.getByRole("button", { name: "Next" }));
    await waitFor(() => expect(last().get("offset")).toBe("50"));
    await waitFor(() => expect(within(screen.getByTestId("vulnerability-hosts")).queryByText("web-1")).not.toBeInTheDocument());
    expect(screen.getByText("the advisory's summary")).toBeInTheDocument();
    expect(screen.getByText("Critical")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Previous" })).toBeEnabled();
  });

  it("goes by the first row on a server older than the advisory summary", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    server.use(http.get("*/api/v1/vulnerabilities/:id", () => HttpResponse.json({ vuln_id: "CVE-1", findings: [{ ...finding, fixed_in: "" }] })));
    renderWithClient(<VulnerabilityDetail id="CVE-1" />);
    await screen.findByTestId("vulnerability-hosts");
    expect(screen.getByText("the row's summary")).toBeInTheDocument();
    expect(screen.getByText(/1 host runs a version/)).toBeInTheDocument();
  });

  it("sends a heading and Next of a host to the server, and an empty later page is not an empty host", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const seen: URLSearchParams[] = [];
    server.use(
      http.get("*/api/v1/hosts/:hostId/vulnerabilities", ({ request }) => {
        const p = new URL(request.url).searchParams;
        seen.push(p);
        return HttpResponse.json(p.get("offset") === "0" ? { host_id: "h1", findings: [finding], has_more: true } : { host_id: "h1", findings: [], has_more: false });
      }),
    );
    const last = () => seen[seen.length - 1]!;
    renderWithClient(<HostVulnerabilities hostId="h1" />);
    const table = await screen.findByTestId("host-vulnerabilities");
    await user.click(within(table).getByRole("button", { name: "CVSS" }));
    await waitFor(() => expect(last().get("sort")).toBe("score"));
    expect(last().get("dir")).toBe("desc");

    await user.click(screen.getByRole("button", { name: "Next" }));
    await waitFor(() => expect(last().get("offset")).toBe("50"));
    expect(await screen.findByRole("button", { name: "Previous" })).toBeEnabled();
    expect(screen.queryByText(i18n.t("vulnerabilities.host.empty"))).not.toBeInTheDocument();
  });
});

describe("libraries of applications", () => {
  it("lists what to fix first, keeps the text an agent sent as text and links the advisory", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const seen: URLSearchParams[] = [];
    server.use(
      http.get("*/api/v1/service-vulnerabilities", ({ request }) => {
        seen.push(new URL(request.url).searchParams);
        return undefined;
      }),
    );
    const opened: string[] = [];
    renderWithClient(<AppVulnerabilities onOpenService={(v) => opened.push(v.service)} />);
    const table = await screen.findByTestId("app-vulnerabilities");
    const rows = within(table).getAllByTestId("app-vulnerability-row");
    expect(rows[0]!).toHaveTextContent("golang.org/x/net v0.20.0 → 0.23.0");
    expect(rows[0]!).toHaveTextContent("Exploited");
    expect(rows[1]!).toHaveTextContent("lodash 4.17.15, 4.17.20 → 4.17.21");
    expect(rows[2]!).toHaveTextContent("left-<b>pad</b>");
    expect(rows[2]!).toHaveTextContent("No fixed version is known.");
    expect(rows[2]!).toHaveTextContent("Installed");
    expect(table.querySelector("b")).toBeNull();
    expect(within(rows[1]!).getByRole("link")).toHaveAttribute("href", "https://osv.dev/vulnerability/GHSA-35jh-r3h4-6jhm");
    await user.click(within(rows[0]!).getByRole("button", { name: "payments" }));
    expect(opened).toEqual(["payments"]);
    await user.click(screen.getByRole("button", { name: /^High/ }));
    await waitFor(() => expect(screen.getAllByTestId("app-vulnerability-row")).toHaveLength(1));
    expect(seen[seen.length - 1]!.get("severity")).toBe("high");
    expect(seen[0]!.has("service")).toBe(false);
  });

  it("shows a service's libraries with what is wrong with them", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    renderWithClient(<LibrariesTab scope={{ service: "checkout" }} />);
    const table = await screen.findByTestId("service-packages");
    expect(within(table).getAllByTestId("service-package-row")).toHaveLength(2);
    expect(await screen.findByTestId("app-vulnerabilities")).not.toHaveTextContent("payments");
    expect(screen.getByText("From 1 report")).toBeInTheDocument();
    await user.type(screen.getByLabelText("Library contains"), "expr");
    await waitFor(() => expect(within(screen.getByTestId("service-packages")).getAllByTestId("service-package-row")).toHaveLength(1));
  });

  it("does not let a silent service pass for a clean one", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    renderWithClient(<LibrariesTab scope={{ service: "legacy" }} />);
    expect(await screen.findByText("This service has not reported its libraries.")).toBeInTheDocument();
    expect(screen.queryByText("No vulnerable library found.")).not.toBeInTheDocument();
  });
});

describe("vulnerability helpers", () => {
  it("formats what the tables show", () => {
    expect(formatScore(9.8)).toBe("9.8");
    expect(formatScore(0)).toBe("–");
    expect(formatScore(null)).toBe("–");
    expect(advisoryLabel({ vuln_id: "CVE-1", cve: "CVE-1" })).toBe("CVE-1");
    expect(advisoryLabel({ vuln_id: "DSA-1", cve: "CVE-1" })).toBe("DSA-1 · CVE-1");
    expect(upgradeText({ version: "1.0", fixed_in: "1.1" })).toBe("1.0 → 1.1");
    expect(upgradeText({ version: "1.0", fixed_in: "" })).toBe("1.0");
    expect(packagesText(["a", "b"], 3)).toBe("a, b");
    expect(packagesText(["a", "b", "c", "d"], 3)).toBe("a, b, c +1");
  });

  it("finds the advisories that cannot be resolved by upgrading", () => {
    const findings = [{ fixed_in: "1.1" }, { fixed_in: "" }] as unknown as Parameters<typeof withoutFix>[0];
    expect(withoutFix(findings)).toHaveLength(1);
  });
});
