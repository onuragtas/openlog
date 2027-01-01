// The scanner page through the real routes: nothing is switched on without agreeing to the text, and what a host or a scanner wrote stays text.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import type { SecurityScanner, SecurityScannerOptionsInput, SecurityScanSettingsInput, SecurityScanTargetInput } from "@/api/security";
import { installerUrl, isLoopback, scannerCommand } from "@/lib/scanner-setup";
import { scanHasNoEngine, scannerIsAway, splitList } from "@/lib/security";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { connectMockScanner, resetMockSecurity, setMockScannerAvailable } from "@/mocks/security";
import { server } from "@/mocks/server";
import { routeTree } from "@/router";
import { SourceNotice } from "./parts";

async function open() {
  await login(MOCK_EMAIL, MOCK_PASSWORD);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient: client }, history: createMemoryHistory({ initialEntries: ["/security/scanner"] }) });
  render(
    <ThemeProvider>
      <QueryClientProvider client={client}>
        <RouterProvider router={router as never} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
  return userEvent.setup();
}

function record<T>(method: "put" | "post", path: string): T[] {
  const seen: T[] = [];
  server.use(
    http[method](`*/api/v1/security/scanner/${path}`, async ({ request }) => {
      seen.push((await request.clone().json()) as T);
      return undefined;
    }),
  );
  return seen;
}

beforeEach(() => {
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => undefined, removeEventListener: () => undefined, addListener: () => undefined, removeListener: () => undefined }));
  vi.stubGlobal("scrollTo", () => undefined);
});
afterEach(() => {
  resetMockSecurity();
  vi.unstubAllGlobals();
});

describe("scanner", () => {
  it("says that checks can run commands and needs agreement before it is switched on", async () => {
    const sent = record<SecurityScanSettingsInput>("put", "settings");
    const user = await open();
    const form = await screen.findByTestId("scanner-settings");
    const save = within(form).getByRole("button", { name: "Save settings" });
    expect(screen.queryByTestId("scanner-consent")).toBeNull();
    await user.click(within(form).getByLabelText("Scan the targets below"));
    expect(screen.getByTestId("scanner-consent")).toHaveTextContent("Checks can run commands on the target.");
    expect(save).toBeDisabled();
    await user.click(within(form).getByLabelText(/I understand this/));
    await user.type(within(form).getByLabelText("Scanner addresses"), "10.0.0.5, 10.0.0.6");
    await user.click(save);
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0]).toMatchObject({ enabled: true, consent_version: 1, source_addresses: ["10.0.0.5", "10.0.0.6"], min_qod: 70 });
    expect(await screen.findByText(/Agreed by/)).toBeInTheDocument();
    expect(screen.queryByTestId("scanner-consent")).toBeNull();
  });

  it("adds a host by choosing one of its own addresses", async () => {
    const sent = record<SecurityScanTargetInput>("post", "targets");
    const user = await open();
    await user.click(await screen.findByRole("button", { name: "Add target" }));
    const form = screen.getByTestId("scan-target-form");
    await within(form).findByRole("option", { name: "db-1 · 10.0.0.12" });
    await user.selectOptions(within(form).getByLabelText("Host and address"), "db-1 · 10.0.0.12");
    await user.click(within(form).getByRole("button", { name: "Add target" }));
    await waitFor(() => expect(sent).toEqual([{ kind: "host", ref: "host-db-1", address: "10.0.0.12", interval_days: 7 }]));
    expect(await screen.findAllByTestId("scan-target-row")).toHaveLength(3);
  });

  it("says that a scan cannot start when no connected scanner has its engine", () => {
    const now = Date.parse("2027-01-01T12:00:00Z");
    const scanner = (engines: { scan: string; ready: boolean }[], over = {}) => ({ last_seen_at: "2027-01-01T11:59:30Z", engines, ...over });
    const nuclei = { scan: "nuclei", ready: true };
    expect(scanHasNoEngine("openvas", [scanner([nuclei])], now)).toBe(true);
    expect(scanHasNoEngine("openvas", [scanner([nuclei, { scan: "openvas", ready: false }])], now)).toBe(true);
    expect(scanHasNoEngine("openvas", [scanner([nuclei]), scanner([{ scan: "openvas", ready: true }])], now)).toBe(false);
    // One that is gone does not count, and nothing is claimed while no scanner says what it can do.
    expect(scanHasNoEngine("openvas", [scanner([nuclei]), scanner([{ scan: "openvas", ready: true }], { last_seen_at: "2027-01-01T11:00:00Z" })], now)).toBe(true);
    expect(scanHasNoEngine("openvas", [scanner([nuclei]), scanner([{ scan: "openvas", ready: true }], { key_revoked: true })], now)).toBe(true);
    expect(scanHasNoEngine("openvas", [], now)).toBe(false);
    expect(scanHasNoEngine("openvas", [scanner([])], now)).toBe(false);
  });

  it("says so next to the target, except for a domain that is not proven yet", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const data = (await (await fetch("/api/v1/security/scanner")).json()) as SecurityScanner;
    for (const s of data.scanners ?? []) s.engines = s.engines.filter((e) => e.scan !== "openvas");
    server.use(http.get("*/api/v1/security/scanner", () => HttpResponse.json(data)));
    await open();
    const rows = await screen.findAllByTestId("scan-target-row");
    expect(rows[0]).toHaveTextContent("cannot start: no connected scanner can do this");
    expect(rows[1]).not.toHaveTextContent("cannot start");
  });

  it("shows how to prove a domain until it is proven", async () => {
    const user = await open();
    const proof = await screen.findByTestId("scan-proof");
    expect(proof).toHaveTextContent("_openlog-scan.shop.example.com");
    expect(proof).toHaveTextContent("openlog-scan=0123456789abcdef");
    await user.click(screen.getByRole("button", { name: "Check proof" }));
    await waitFor(() => expect(screen.queryByTestId("scan-proof")).toBeNull());
  });

  it("shows why a run is partial and what was not reported, as text", async () => {
    const user = await open();
    const rows = await screen.findAllByTestId("scan-job-row");
    expect(rows[0]).toHaveTextContent("Running, 40%");
    expect(rows[1]).toHaveTextContent("io pressure is 64%");
    await user.click(within(rows[0]!).getByRole("button", { name: "2 log lines" }));
    const list = await screen.findByTestId("scan-suppressed");
    await waitFor(() => expect(list).toHaveTextContent("<img src=x>"));
    expect(list.querySelector("img")).toBeNull();
    expect(screen.getByTestId("scanner")).toHaveTextContent("no templates");
  });

  it("shows a command for a new scanner and notices when it connects", async () => {
    const user = await open();
    await user.click(await screen.findByRole("button", { name: "Set up another scanner" }));
    const command = await screen.findByTestId("scanner-command");
    const code = `ole_${"0123456789abcdef".repeat(3)}`;
    expect(command.textContent).toMatch(new RegExp(`install-server\\.sh \\| sudo sh -s -- --scanner-code ${code}$`));
    await user.click(screen.getByLabelText(/On another machine with Docker/));
    await user.click(screen.getByLabelText(/Also scan network services/));
    expect(command).toHaveTextContent(`--scanner-code ${code} --api-url ${window.location.origin} --openvas`);
    expect(screen.getByText(/Plan at least 8 GB/)).toBeInTheDocument();
    expect(screen.getByText(/which another machine cannot reach/)).toBeInTheDocument(); // the tests run on localhost
    connectMockScanner("web-2");
    expect(await screen.findByTestId("scanner-connected", {}, { timeout: 6000 })).toHaveTextContent("web-2 is connected");
    expect(screen.queryByTestId("scanner-command")).toBeNull();
    expect(screen.getAllByTestId("scanner")[0]).toHaveTextContent("Starting");
  }, 15_000);

  it("removes a scanner after asking", async () => {
    const user = await open();
    const scanner = await screen.findByTestId("scanner");
    await user.click(within(scanner).getByRole("button", { name: "Remove" }));
    expect(screen.getByTestId("scanner")).toBeInTheDocument();
    await user.click(within(scanner).getByRole("button", { name: "Remove and revoke its key" }));
    await waitFor(() => expect(screen.queryByTestId("scanner")).toBeNull());
  });

  it("sends the GitHub token once, and not again when something else changes", async () => {
    const sent = record<SecurityScannerOptionsInput>("put", "options");
    const user = await open();
    const form = await screen.findByTestId("scanner-options");
    expect(within(form).getByTestId("from-environment-nuclei_rate")).toHaveTextContent("compose has this from its environment: 10");
    const token = within(form).getByLabelText("GitHub token");
    expect(token).toHaveAttribute("type", "password");
    await user.type(token, "github_pat_0123456789abcdef");
    await user.click(within(form).getByRole("button", { name: "Save" }));
    await within(form).findByTestId("token-stored");
    expect(sent[0]).toEqual({ disabled_scans: [], nuclei_rate: 30, nuclei_updates: true, ct_url: "https://crt.sh", github_api_url: "https://api.github.com", github_token: "github_pat_0123456789abcdef" });
    expect(token).toHaveValue("");
    await user.click(within(form).getByLabelText(/Web exposure/));
    await user.click(within(form).getByLabelText(/Fetch newer Nuclei templates/));
    await user.click(within(form).getByLabelText("Look for certificates of the domains"));
    await user.click(within(form).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]).toEqual({ disabled_scans: ["nuclei"], nuclei_rate: 30, nuclei_updates: false, ct_url: "off", github_api_url: "https://api.github.com" });
    // Another address needs the token again.
    const url = within(form).getByLabelText("GitHub API");
    await user.clear(url);
    await user.type(url, "https://github.example.com/api/v3");
    expect(within(form).getByText(/only. Enter the token for the new address/)).toBeInTheDocument();
    expect(within(form).getByRole("button", { name: "Save" })).toBeDisabled();
  });

  it("is not offered where organizations are customers", async () => {
    setMockScannerAvailable(false);
    await open();
    expect(await screen.findByText(/Scanning is not switched on/)).toBeInTheDocument();
    expect(screen.queryByTestId("scanner-settings")).toBeNull();
  });
});

describe("rules of the page", () => {
  it("makes commands that a shell reads in one way only", () => {
    const code = `ole_${"a".repeat(48)}`;
    expect(scannerCommand({ version: "0.1.157", code, apiUrl: "https://apm.resoft.org", openvas: true })).toBe(
      `curl -fsSL https://github.com/onuragtas/openlog/releases/download/v0.1.157/install-server.sh | sudo sh -s -- --scanner-code ${code} --api-url https://apm.resoft.org --openvas`,
    );
    expect(scannerCommand({ version: "0.1.157" })).toMatch(/ --scanner$/);
    for (const bad of ["ole_x", `${code};id`, `$(id)${code}`]) expect(scannerCommand({ code: bad })).toBeNull();
    for (const bad of ["https://a b", "https://a;id", "https://a/$(id)", "javascript:alert(1)", "https://u:p@a"]) expect(scannerCommand({ code, apiUrl: bad })).toBeNull();
    expect(installerUrl("0.0.0-dev")).toBe(installerUrl());
    expect(installerUrl("1.0.0 && id")).toBe(installerUrl());
    expect([isLoopback("http://127.0.0.1:8080"), isLoopback("http://localhost"), isLoopback("https://apm.resoft.org")]).toEqual([true, true, false]);
  });

  it("knows a silent scanner and splits lists", () => {
    const now = Date.parse("2027-01-01T12:00:00Z");
    expect(scannerIsAway("2027-01-01T11:51:00Z", now)).toBe(false);
    expect(scannerIsAway("2027-01-01T11:49:00Z", now)).toBe(true);
    expect(splitList(" a, ,b ,")).toEqual(["a", "b"]);
  });

  it("links the licence in the notice and nothing when there is none", () => {
    const { container, rerender } = render(<SourceNotice notice="Contains <b>data</b>: https://opendatacommons.org/licenses/odbl/1-0/" />);
    expect(screen.getByRole("link")).toHaveAttribute("href", "https://opendatacommons.org/licenses/odbl/1-0/");
    expect(container.querySelector("b")).toBeNull();
    rerender(<SourceNotice notice={undefined} />);
    expect(container).toBeEmptyDOMElement();
  });
});
