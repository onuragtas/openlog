import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRootRoute, createRoute, createRouter, Outlet, RouterProvider } from "@tanstack/react-router";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCsrfToken } from "@/api/auth";
import i18n from "@/i18n";
import { mockAuth } from "@/mocks/account";
import { overviewMock } from "@/mocks/overview";
import { server } from "@/mocks/server";
import { OverviewPage } from "@/routes/overview";

beforeEach(async () => {
  overviewMock.reset();
  mockAuth.signIn();
  setCsrfToken(mockAuth.get().csrf);
  await i18n.changeLanguage("en");
});
afterEach(cleanup);

function page(path = "/overview") {
  const root = createRootRoute({ component: Outlet });
  const routes = ["/overview", "/$", "/add-data", "/add-data/$"].map((p) => createRoute({ getParentRoute: () => root, path: p, component: p === "/overview" ? OverviewPage : () => null }));
  const router = createRouter({ routeTree: root.addChildren(routes), history: createMemoryHistory({ initialEntries: [path] }) });
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
      <RouterProvider router={router as never} />
    </QueryClientProvider>,
  );
  return router;
}

const headings = () => screen.getAllByRole("heading", { level: 2 }).map((h) => h.textContent);

it("shows what needs somebody first, with links that keep the range", async () => {
  page("/overview?range=7d");
  expect(await screen.findByText("8 things need you")).toBeTruthy();
  const first = screen.getByTestId("overview-first");
  expect(within(first).getAllByRole("listitem")).toHaveLength(6);
  expect(within(first).getByRole("link", { name: /CPU 94%/ }).getAttribute("href")).toMatch(/\/alerts\/incidents\/.+range=7d/);
  fireEvent.click(within(first).getByRole("button", { name: "Show all 9" }));
  expect(within(first).getAllByRole("listitem")).toHaveLength(9);
  // Every chart is an image that says what it shows.
  for (const c of screen.getAllByTestId("overview-chart")) expect(c.getAttribute("aria-label")).toMatch(/\w+.+\d/);
  expect(screen.getByRole("img", { name: /Catalog API: 96.2% up, failures in 2 of 30 parts/ })).toBeTruthy();
});

it("arranges the sections with buttons and keeps that on the server", async () => {
  page();
  fireEvent.click(await screen.findByRole("button", { name: "Edit" }));
  fireEvent.click(screen.getByRole("button", { name: "Move Checks up" }));
  await waitFor(() => expect(headings().slice(-2)).toEqual(["Checks", "Security"]));
  expect(document.activeElement?.getAttribute("aria-label")).toBe("Move Checks up");
  fireEvent.click(screen.getByRole("button", { name: "Show Machines" }));
  await waitFor(() => expect(overviewMock.puts.at(-1)).toEqual({ order: ["first", "changes", "anomalies", "machines", "applications", "checks", "security"], hidden: ["machines"] }));
  expect(screen.queryByTestId("overview-machines")).toBeNull();
});

it("arranges them by dragging", async () => {
  page();
  fireEvent.click(await screen.findByRole("button", { name: "Edit" }));
  const row = (s: string) => document.querySelector(`[data-section="${s}"]`)!;
  const dataTransfer = { setData: () => undefined, effectAllowed: "" };
  fireEvent.dragStart(row("security"), { dataTransfer });
  fireEvent.dragOver(row("first"), { dataTransfer });
  fireEvent.drop(row("first"), { dataTransfer });
  await waitFor(() => expect(overviewMock.puts.at(-1)?.order.slice(0, 2)).toEqual(["security", "first"]));
});

it("offers the first host on a new installation, and no empty sections", async () => {
  overviewMock.scenario = "new";
  page();
  expect(await screen.findByText("Add your first host")).toBeTruthy();
  expect(screen.getByRole("link", { name: "Add a host" }).getAttribute("href")).toContain("/add-data/linux");
  expect(screen.queryByTestId("overview-machines")).toBeNull();
});

it("says which part could not be read and shows the others", async () => {
  overviewMock.scenario = "failed";
  page();
  const apps = await screen.findByTestId("overview-applications");
  expect(apps.textContent).toContain("This could not be read just now");
  expect(screen.getByTestId("overview-machines").textContent).toContain("41");
});

it("leaves sudden changes out on a server without them, and has the usual order without a stored one", async () => {
  overviewMock.scenario = "bare";
  server.use(http.get("*/api/v1/users/me/overview", () => HttpResponse.json({ error: { code: "not_found", message: "no such endpoint" } }, { status: 404 })));
  page();
  expect(await screen.findByTestId("overview-machines")).toBeTruthy();
  expect(screen.queryByTestId("overview-anomalies")).toBeNull();
  expect(screen.queryByRole("button", { name: "Edit" })).toBeNull();
  expect(screen.getByTestId("overview-checks").textContent).toContain("No check, job or objective is set up yet.");
});

it("keeps the rest of the page when a section cannot be drawn", async () => {
  const res = await fetch("/api/v1/overview?range=24h");
  const body = (await res.json()) as { anomalies: { items: { series: { t: unknown }[] }[] } };
  for (const x of body.anomalies.items) for (const p of x.series) p.t = "not a time";
  server.use(http.get("*/api/v1/overview", () => HttpResponse.json(body)));
  // A chart is only drawn once it has a width.
  const wide = (cb: ResizeObserverCallback) => ({ observe: () => cb([{ contentRect: { width: 400 } }] as never, {} as never), unobserve: () => undefined, disconnect: () => undefined });
  vi.stubGlobal("ResizeObserver", vi.fn(function (cb: ResizeObserverCallback) { return wide(cb); }));
  const quiet = vi.spyOn(console, "error").mockImplementation(() => undefined);
  page();
  expect(await screen.findByTestId("overview-broken")).toBeTruthy();
  expect(screen.getByTestId("overview-first")).toBeTruthy();
  expect(screen.getByTestId("overview-checks")).toBeTruthy();
  quiet.mockRestore();
  vi.unstubAllGlobals();
});

it("says that it is starting instead of an empty box", async () => {
  const body = (await (await fetch("/api/v1/overview?range=24h")).json()) as { anomalies: object };
  body.anomalies = { state: "ok", total: 0, items: [], coverage: { watched: 0, learning: 0, learning_until: null, state: "starting" } };
  server.use(http.get("*/api/v1/overview", () => HttpResponse.json(body)));
  page();
  expect((await screen.findByTestId("overview-anomalies")).textContent).toContain(i18n.t("anomalies.coverage.starting"));
});
