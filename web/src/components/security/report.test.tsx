// The security report through the real routes (docs/contracts/security.md §17, D-195).
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import { formatFixTime, onTimeShare, parseReportDays } from "@/lib/security";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { resetMockSecurity } from "@/mocks/security";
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

const LONG = { timeout: 15_000 };

beforeEach(() => {
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => undefined, removeEventListener: () => undefined, addListener: () => undefined, removeListener: () => undefined, dispatchEvent: () => false, onchange: null }));
  vi.stubGlobal("scrollTo", () => undefined);
});
afterEach(() => {
  resetMockSecurity();
  vi.unstubAllGlobals();
});

// The same examples as in mobile/test/security_report_test.dart.
it("writes how long a fix took", () => {
  const cases: [number | null, string, string][] = [
    [null, "–", "–"], [10, "1 minute", "1 dakika"], [2400, "40 minutes", "40 dakika"], [72_000, "20 hours", "20 saat"], [86_400, "1 day", "1 gün"], [100_000, "28 hours", "28 saat"],
    [216_000, "2.5 days", "2,5 gün"], [604_800, "7 days", "7 gün"],
  ];
  for (const [seconds, en, tr] of cases) expect([formatFixTime(seconds, "en"), formatFixTime(seconds, "tr")]).toEqual([en, tr]);
  expect([onTimeShare({ fixed_with_target: 0, fixed_in_time: 0 }), onTimeShare({ fixed_with_target: 4, fixed_in_time: 3 })]).toEqual([null, 0.75]);
  expect(["90", 365, 30, "7", undefined].map(parseReportDays)).toEqual([90, 365, undefined, undefined, undefined]);
});

it("shows who made it, the numbers, what is not watched and what it does not cover", async () => {
  const { router, user } = await open("/security/report");
  expect(await screen.findByTestId("report-head", {}, LONG)).toHaveTextContent(MOCK_EMAIL);
  expect(screen.getByRole("heading", { name: "Security report: Default" })).toBeVisible();
  expect(screen.getByTestId("fix-high")).toHaveTextContent(/7 days.*3\.5 days78% \(7\/9\)4 \(3 hours\)/);
  expect(screen.getByTestId("fix-low")).toHaveTextContent(/90 days.*–/);
  expect(screen.getByTestId("report-areas-todo")).toHaveTextContent(/Security sensor: 2 of 3 hosts.*Outbound connections: Somebody switched it off/);
  expect(screen.getByTestId("report-exceptions")).toHaveTextContent(/Reason: .*Owner: /);
  expect(screen.getByTestId("report-blocks")).toHaveTextContent("203.0.113.77");
  expect(screen.getByTestId("report-not-covered").children).toHaveLength(6);
  expect(screen.getByTestId("report-worst").children).toHaveLength(2);
  expect(screen.getAllByText(/more (is|are) not shown here/).length).toBeGreaterThan(0);
  await user.selectOptions(screen.getByLabelText("Period"), "90");
  await waitFor(() => expect(router.state.location.search).toEqual({ days: 90 }));
  expect(await within(await screen.findByTestId("report-head", {}, LONG)).findByText(/last 90 days/)).toBeVisible();
});

it("names the PDF after the report while it prints", async () => {
  const print = vi.fn();
  vi.stubGlobal("print", print);
  const { user } = await open("/security/report");
  await screen.findByTestId("report-head", {}, LONG);
  document.title = "openlog";
  await user.click(screen.getByRole("button", { name: "Print or save as PDF" }));
  expect(print).toHaveBeenCalledOnce();
  expect(document.title).toMatch(/^Security report Default \d{4}-\d\d-\d\d$/);
  fireEvent(window, new Event("afterprint"));
  expect(document.title).toBe("openlog");
});

it("says so when the server is older than the report", async () => {
  server.use(http.get("*/api/v1/security/report", () => HttpResponse.json({ error: { code: "not_found", message: "not found" } }, { status: 404 })));
  await open("/security/report");
  expect(await screen.findByText(/This server does not offer this yet/, {}, LONG)).toBeVisible();
  expect(screen.getByRole("button", { name: "Print or save as PDF" })).toBeDisabled();
});
