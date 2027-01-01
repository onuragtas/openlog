// The scanner page through the real routes: nothing is switched on without agreeing to the text, and what a host or a scanner wrote stays text.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import type { SecurityScanSettingsInput, SecurityScanTargetInput } from "@/api/security";
import { scannerIsAway, splitList } from "@/lib/security";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { resetMockSecurity, setMockScannerAvailable } from "@/mocks/security";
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

  it("is not offered where organizations are customers", async () => {
    setMockScannerAvailable(false);
    await open();
    expect(await screen.findByText(/Scanning is not available/)).toBeInTheDocument();
    expect(screen.queryByTestId("scanner-settings")).toBeNull();
  });
});

describe("rules of the page", () => {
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
