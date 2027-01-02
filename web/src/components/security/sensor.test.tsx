// The security sensor through the real routes: the list of sensors, the outbound allowlist and the host page's Security tab. What a
// host reports may be an attacker's own words, so several tests check that it stays text.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD, setMockRole } from "@/mocks/account";
import { HOST_IDS } from "@/mocks/fixtures";
import { MOCK_FINDING_IDS, resetMockSecurity } from "@/mocks/security";
import { mockBaselines, mockInbound, mockOutbound, resetMockSensors } from "@/mocks/security-sensor";
import { server } from "@/mocks/server";
import { routeTree } from "@/router";

async function open(url: string) {
  await login(MOCK_EMAIL, MOCK_PASSWORD);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient: client }, history: createMemoryHistory({ initialEntries: [url] }) });
  render(
    <ThemeProvider>
      <QueryClientProvider client={client}>
        <RouterProvider router={router as never} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
  return { router, user: userEvent.setup() };
}

/** Records the requests to a path and lets the mock answer them. */
function record(method: "get" | "post", path: string) {
  const seen: { query: URLSearchParams; body: unknown }[] = [];
  server.use(
    http[method](path, async ({ request }) => {
      seen.push({ query: new URL(request.url).searchParams, body: method === "post" ? await request.clone().json() : null });
      return undefined;
    }),
  );
  return seen;
}

const olderServer = (path: string) => server.use(http.get(path, () => HttpResponse.json({ error: { code: "not_found", message: "no such endpoint" } }, { status: 404 })));
const rowOf = (text: string) => screen.getByText(text).closest("tr")!;

beforeEach(() => {
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => undefined, removeEventListener: () => undefined, addListener: () => undefined, removeListener: () => undefined }));
  vi.stubGlobal("scrollTo", () => undefined);
});
afterEach(() => {
  resetMockSecurity();
  resetMockSensors();
  vi.unstubAllGlobals();
});

describe("sensors", () => {
  it("lists them with their state and what is worth knowing", async () => {
    await open("/security/sensors");
    // The first test of each page also waits for its code to load.
    const table = await screen.findByTestId("security-sensors", {}, { timeout: 10_000 });
    expect(within(table).getAllByTestId("sensor-row")).toHaveLength(3);
    const degraded = rowOf("db-1.shop.internal");
    expect(degraded).toHaveTextContent("Degraded");
    expect(degraded).toHaveTextContent("the kernel has no BTF <b>6.1</b>");
    expect(degraded).toHaveTextContent("12 events lost");
    expect(degraded).toHaveTextContent("340 events waiting on the host");
    expect(table.querySelector("b")).toBeNull();
    const web = rowOf("web-1.shop.internal");
    expect(web).toHaveTextContent("Working");
    // Connections were learned long ago and nothing is lost or waiting; UDP is seen only since the sensor was updated.
    expect(web).toHaveTextContent(/Learning outgoing UDP until/);
    expect(web).not.toHaveTextContent(/Learning outgoing connections|lost|waiting/);
    expect(within(web).getByRole("link", { name: "2" })).toHaveAttribute("href", expect.stringContaining(`subject_id=${HOST_IDS.web}`));
    expect(rowOf("worker-1")).toHaveTextContent(/Silent.*Learning outgoing connections until/);
  });

  it("searches on the server and says what a sensor is when there is none", async () => {
    const seen = record("get", "*/api/v1/security/sensors");
    const { user, router } = await open("/security/sensors");
    await screen.findByTestId("security-sensors");
    await user.type(screen.getByRole("searchbox"), "db-{Enter}");
    await waitFor(() => expect(screen.getAllByTestId("sensor-row")).toHaveLength(1));
    expect(seen.at(-1)!.query.get("q")).toBe("db-");
    expect(router.state.location.search).toMatchObject({ q: "db-" });
    server.use(http.get("*/api/v1/security/sensors", () => HttpResponse.json({ sensors: [], total: 0, has_more: false })));
    await user.clear(screen.getByRole("searchbox"));
    await user.type(screen.getByRole("searchbox"), "{Enter}");
    expect(await screen.findByText("No host runs the security sensor yet.")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Install the security sensor" })).toHaveAttribute("href", expect.stringContaining("/guide/security-sensor"));
  });

  it("explains a change to a host before it is confirmed", async () => {
    const { user } = await open("/security/sensors");
    await screen.findByTestId("security-sensors");
    await user.click(within(rowOf("web-1.shop.internal")).getByRole("button", { name: "Take current files as new baseline" }));
    expect(screen.getByText(/comes within 6 hours or when the sensor is restarted/)).toBeInTheDocument();
    expect(mockBaselines()).toEqual([]);
    await user.click(screen.getByRole("button", { name: "Take the new baseline" }));
    expect(await screen.findByText("The next complete report becomes the baseline.")).toBeInTheDocument();
    expect(mockBaselines()).toEqual([HOST_IDS.web]);

    await user.click(within(rowOf("worker-1")).getByRole("button", { name: "Remove sensor" }));
    expect(screen.getByText(/its findings stay/)).toBeInTheDocument();
    expect(screen.getAllByTestId("sensor-row")).toHaveLength(3);
    await user.click(screen.getByRole("button", { name: "Remove the sensor" }));
    await waitFor(() => expect(screen.getAllByTestId("sensor-row")).toHaveLength(2));
  });

  it("is not an error on an older server", async () => {
    olderServer("*/api/v1/security/sensors");
    await open("/security/sensors");
    expect(await screen.findByText(/does not offer this yet/)).toBeInTheDocument();
    expect(screen.queryByRole("alert")).toBeNull();
  });
});

describe("outbound allowlist", () => {
  it("selects everything but the programs that connect to what they are told to", async () => {
    const seen = record("post", "*/api/v1/security/outbound/rules");
    const { user } = await open("/security/outbound");
    const table = await screen.findByTestId("outbound-proposed");
    expect(within(table).getAllByTestId("proposal-row")).toHaveLength(3);
    expect(rowOf("/opt/app/server")).toHaveTextContent(/Own network.*5432.*All hosts · seen on 2/);
    expect(rowOf("/usr/lib/apt/methods/http")).toHaveTextContent("Any address");
    await waitFor(() => expect(rowOf("/usr/sbin/rsyslogd")).toHaveTextContent("web-1.shop.internal"));
    const single = screen.getByTestId("outbound-single");
    expect(single).toHaveTextContent("Download tool: connects to whatever it is told to");
    expect(within(single).queryByRole("checkbox")).toBeNull();

    await user.click(screen.getByRole("checkbox", { name: "Select all (3)" }));
    await user.click(screen.getByRole("button", { name: "Allow selected" }));
    expect(await screen.findByText("Nothing is waiting for a decision.")).toBeInTheDocument();
    expect(seen[0]!.body).toEqual({
      rules: [
        { host_id: "", program: "/opt/app/server", destination: "internal", port: 5432, decision: "allow" },
        { host_id: "", program: "/usr/lib/apt/methods/http", destination: "any", port: 80, decision: "allow" },
        { host_id: HOST_IDS.web, program: "/usr/sbin/rsyslogd", destination: "203.0.113.20", port: 514, decision: "allow" },
      ],
    });
    expect(screen.getAllByTestId("single-row")).toHaveLength(2);

    await user.click(within(screen.getAllByTestId("single-row")[1]!).getByRole("button", { name: "Reject" }));
    await waitFor(() => expect(screen.getAllByTestId("single-row")).toHaveLength(1));
    expect(mockOutbound().rules.find((r) => r.program === "/usr/bin/python3")).toMatchObject({ decision: "reject", port: 443, host_id: HOST_IDS.web });
  });

  it("switches the alerts and says how many hosts have learned", async () => {
    const { user } = await open("/security/outbound");
    const alerts = await screen.findByRole("switch", { name: "Alert on connections outside the allowlist" });
    expect(screen.getByTestId("outbound-hosts")).toHaveTextContent(/Hosts still learning1.*Hosts that have learned \(7 days\)2/);
    expect(alerts).not.toBeChecked();
    await user.click(alerts);
    await waitFor(() => expect(screen.getByRole("switch", { name: "Alert on connections outside the allowlist" })).toBeChecked());
    expect(mockOutbound().alerts_enabled).toBe(true);
  });

  it("shows the rules as text and deletes one after a confirmation", async () => {
    const { user } = await open("/security/outbound");
    const table = await screen.findByTestId("outbound-rules");
    expect(rowOf("/usr/sbin/ntpd")).toHaveTextContent(/Allowed.*Any address.*123.*All hosts.*time <b>servers<\/b>.*grace@example.com/);
    expect(rowOf("/opt/old/agent")).toHaveTextContent(/Rejected.*203\.0\.113\.9.*Any port/);
    expect(table.querySelector("b")).toBeNull();
    await user.click(within(rowOf("/opt/old/agent")).getByRole("button", { name: "Delete" }));
    expect(mockOutbound().rules).toHaveLength(2);
    await user.click(screen.getByRole("button", { name: "Delete the rule" }));
    await waitFor(() => expect(screen.queryByText("/opt/old/agent")).toBeNull());
  });

  it("adds a rule by hand and shows why the server refuses one", async () => {
    const { user } = await open("/security/outbound");
    const form = await screen.findByTestId("outbound-form");
    const save = within(form).getByRole("button", { name: "Add rule" });
    await user.type(within(form).getByLabelText("Program"), "/opt/new/app");
    await user.type(within(form).getByLabelText("Destination"), "example.com");
    await user.type(within(form).getByLabelText("Port"), "0");
    await user.click(save);
    expect(await within(form).findByRole("alert")).toHaveTextContent("destination: must be an address, a network such as 203.0.113.0/24, internal or any");

    await user.clear(within(form).getByLabelText("Destination"));
    await user.type(within(form).getByLabelText("Destination"), "203.0.113.0/24");
    await user.type(within(form).getByLabelText("Host"), "nobody");
    await user.click(save);
    await waitFor(() => expect(within(form).getByRole("alert")).toHaveTextContent(/No host with a sensor has this name/));

    await user.clear(within(form).getByLabelText("Host"));
    await user.type(within(form).getByLabelText("Host"), "worker-1");
    await user.type(within(form).getByLabelText("Note"), "new app");
    await user.selectOptions(within(form).getByLabelText("Protocol"), "UDP only");
    await user.click(save);
    await screen.findByText("/opt/new/app");
    expect(mockOutbound().rules.find((r) => r.program === "/opt/new/app")).toMatchObject({ host_id: HOST_IDS.worker, destination: "203.0.113.0/24", port: 0, protocol: "udp", decision: "allow", note: "new app" });
    expect(screen.getByText("Any port/udp")).toBeInTheDocument();
    expect(within(form).getByLabelText("Program")).toHaveValue("");
  });
});

describe("the host page", () => {
  it("says which checks of its setup ran, and why one did not", async () => {
    await open(`/hosts/${HOST_IDS.web}?tab=security`);
    const checks = await screen.findByTestId("host-checks", {}, { timeout: 10_000 });
    expect(within(checks).getByText("Databases without a password").closest("tr")).toHaveTextContent("2 open findings");
    const ssh = within(checks).getByText("SSH server").closest("tr")!;
    expect(ssh).toHaveTextContent("sshd lets passwords in <b>by default</b>");
    expect(ssh).toHaveTextContent("Nothing found");
    const packages = within(checks).getByText("System programs and sign-in modules").closest("tr")!;
    expect(packages).toHaveTextContent("there is no dpkg or rpm on this host to compare with");
    expect(packages).toHaveTextContent("Did not run");
    expect(packages).not.toHaveTextContent("Nothing found");
  });

  it("sums up the hardening as one number, with what is missing and how to put it right", async () => {
    await open(`/hosts/${HOST_IDS.web}?tab=security`);
    const box = await screen.findByTestId("host-hardening", {}, { timeout: 10_000 });
    expect(box).toHaveTextContent("75%");
    expect(box).toHaveTextContent("3 of 4 settings are right");
    const firewall = within(box).getByText("A firewall is set up on the host").closest("li")!;
    expect(firewall).toHaveTextContent("none is set up <b>on the host</b>");
    expect(firewall).toHaveTextContent("ufw allow ssh && ufw enable");
    expect(within(box).getByText("The clock is kept right").closest("li")).not.toHaveTextContent("timedatectl");
  });

  it("leaves the checks out on a server that does not know them", async () => {
    await open(`/hosts/${HOST_IDS.db}?tab=security`);
    await screen.findByTestId("host-sensor", {}, { timeout: 10_000 });
    expect(screen.queryByText("Setup checks")).toBeNull();
    expect(screen.queryByTestId("host-hardening")).toBeNull();
  });

  it("shows the sensor, its files and events as text", async () => {
    const seen = record("get", "*/api/v1/security/events");
    const { user } = await open(`/hosts/${HOST_IDS.web}?tab=security&range=6h`);
    const page = await screen.findByTestId("host-security", {}, { timeout: 10_000 });
    expect(await within(page).findByTestId("host-sensor")).toHaveTextContent("Working");
    expect(within(page).getByTestId("sensor-categories")).toHaveTextContent(/SSH server3.*SSH keys4/);
    expect(within(page).getByText("/home/<i>bob</i>/.ssh/authorized_keys")).toBeInTheDocument();
    expect(within(page).getByText("openssh-server · differs from the package")).toBeInTheDocument();
    expect(await within(page).findByText("curl -o /tmp/x https://example.com/<script>alert(1)</script>")).toBeInTheDocument();
    expect(within(page).getByText("/opt/app/server → [2001:db8::1]:5432")).toBeInTheDocument();
    expect(page.querySelector("i, script")).toBeNull();
    const first = seen[0]!.query;
    expect(first.get("host_id")).toBe(HOST_IDS.web);
    expect(Number(first.get("to")) - Number(first.get("from"))).toBe(6 * 3_600_000);
    expect(first.has("kind")).toBe(false);

    await user.selectOptions(within(page).getByLabelText("Kind"), "connection");
    await waitFor(() => expect(within(page).getAllByTestId("event-row")).toHaveLength(3));
    expect(within(page).getByText("/opt/app/server → 203.0.113.53:443/udp")).toBeInTheDocument();
    await user.type(within(page).getByLabelText("Search"), "203.0.113.7{Enter}");
    await waitFor(() => expect(within(page).getAllByTestId("event-row")).toHaveLength(1));
    expect(Object.fromEntries(seen.at(-1)!.query)).toMatchObject({ kind: "connection", q: "203.0.113.7", limit: "50" });
  });

  it("links to the open findings of this host, which the list can let go of", async () => {
    const findings = record("get", "*/api/v1/security/findings");
    const { user } = await open(`/hosts/${HOST_IDS.web}?tab=security`);
    await user.click(await screen.findByRole("link", { name: "2 open findings" }));
    const filter = await screen.findByTestId("subject-filter");
    expect(Object.fromEntries(findings[0]!.query)).toMatchObject({ subject_type: "host", subject_id: HOST_IDS.web, status: "open,acknowledged" });
    await waitFor(() => expect(filter).toHaveTextContent("Only findings on web-1.shop.internal"));
    await user.click(within(filter).getByRole("button", { name: "Show all findings" }));
    await waitFor(() => expect(findings.at(-1)!.query.has("subject_id")).toBe(false));
  });

  it("shows the findings of a host without a sensor, and how to install one", async () => {
    server.use(http.get("*/api/v1/security/sensors/:hostId", () => HttpResponse.json({ error: { code: "not_found", message: "not found" } }, { status: 404 })));
    const { user, router } = await open(`/hosts/${HOST_IDS.web}?tab=security`);
    expect(await screen.findByRole("tab", { name: "Security", selected: true })).toBeInTheDocument();
    const findings = await screen.findByTestId("host-findings");
    expect(within(findings).getByRole("link", { name: /^SSH password login after repeated failures/ })).toBeInTheDocument();
    await user.click(within(await screen.findByTestId("host-no-sensor")).getByRole("link", { name: "Install the sensor" }));
    await waitFor(() => expect(router.state.location.pathname).toBe("/add-data/security/sensor"));
  });

  it("does not ask for a member", async () => {
    setMockRole("member");
    const seen = record("get", "*/api/v1/security/sensors/:hostId");
    await open(`/hosts/${HOST_IDS.web}`);
    await screen.findByRole("tab", { name: "Overview" });
    expect(screen.queryByRole("tab", { name: "Security" })).toBeNull();
    expect(seen).toEqual([]);
  });
});

it("says what a rule reads and which technique it is about, when the server does", async () => {
  await open("/security/rules");
  const row = (await screen.findByText("openlog.sensor-ssh-key")).closest("tr")!;
  expect(within(row).getByTestId("rule-facts")).toHaveTextContent("Reads: sensor, files");
  expect(within(row).getByText("T1098.004")).toBeInTheDocument();
  expect(within(rowOf("openlog.sudo-new-user")).queryByTestId("rule-facts")).toBeNull();
});

describe("connections from the internet", () => {
  it("shows what connected, and stores who is expected", async () => {
    const { user } = await open("/security/settings");
    const form = await screen.findByTestId("inbound-settings", {}, { timeout: 10_000 });
    expect(within(form).getByTestId("inbound-seen")).toHaveTextContent("2 addresses, among them 203.0.113.9, 2001:db8:1:2::/64");
    const box = within(form).getByLabelText("Expected addresses");
    expect(box).toHaveValue("198.51.100.0/24");
    await user.click(within(form).getByRole("checkbox"));
    await user.type(box, "{enter}example.com");
    await user.click(within(form).getByRole("button", { name: "Save" }));
    await within(form).findByText(/is not an address, a network or any/);
    await user.clear(box);
    await user.type(box, "203.0.113.0/24 443{enter}{enter}any 25");
    await user.click(within(form).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(mockInbound()).toMatchObject({ alerts_enabled: true, expected: ["203.0.113.0/24 443", "any 25"] }));
  });

  it("is not there on a server that does not know it", async () => {
    server.use(http.get("*/api/v1/security/inbound", () => HttpResponse.json({ error: { code: "not_found", message: "not found" } }, { status: 404 })));
    await open("/security/settings");
    await screen.findByTestId("address-settings", {}, { timeout: 10_000 });
    expect(screen.queryByTestId("inbound-settings")).toBeNull();
  });
});

describe("the evidence of a host", () => {
  it("is shown with the finding, as text", async () => {
    await open(`/security/findings/${MOCK_FINDING_IDS.login}`);
    const box = await screen.findByTestId("host-evidence", {}, { timeout: 10_000 });
    expect(box).toHaveTextContent("A shell on a network connection");
    expect(box).toHaveTextContent("started by 50, user www-data: php-fpm");
    expect(box).toHaveTextContent("bash (process 51) <img src=x>");
    expect(box.querySelector("img")).toBeNull();
    expect(box).toHaveTextContent("Something was left out");
  });

  it("takes no room when there is none", async () => {
    await open(`/security/findings/${MOCK_FINDING_IDS.sudo}`);
    await screen.findByText("alice as postgres", {}, { timeout: 10_000 });
    expect(screen.queryByTestId("host-evidence")).toBeNull();
  });
});
