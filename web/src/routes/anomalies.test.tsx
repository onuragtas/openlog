import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import type { AlertIncident } from "@/api/alerts";
import { anomalySettingsQuery } from "@/api/anomalies";
import i18n from "@/i18n";
import { anomalyNormal, anomalyValue } from "@/lib/anomalies";
import { incidentTitle } from "@/lib/incidents";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { MOCK_ANOMALY_IDS, resetMockAnomalies } from "@/mocks/anomalies";
import { routeTree } from "@/router";

const charts = vi.hoisted(() => [] as { title: string; band?: unknown; markers?: { label: string }[]; series?: { label: string; points: [number, number][] }[] }[]);
vi.mock("@/components/TimeSeriesChart", () => ({
  TimeSeriesChart: (p: (typeof charts)[number]) => {
    charts.push(p);
    return <div data-testid="chart">{p.title}</div>;
  },
}));

function open(path: string) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient: client }, history: createMemoryHistory({ initialEntries: [path] }) });
  render(
    <ThemeProvider>
      <QueryClientProvider client={client}>
        <RouterProvider router={router as never} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
  return { client, router };
}

beforeEach(async () => {
  window.scrollTo = () => {};
  charts.length = 0;
  resetMockAnomalies();
  await login(MOCK_EMAIL, MOCK_PASSWORD);
});

describe("sudden changes", { timeout: 20_000 }, () => {
  it("lists what is going on, and says what is watched and until when it learns", async () => {
    const user = userEvent.setup();
    open("/anomalies");
    const rows = await screen.findAllByTestId("anomaly-row");
    expect(rows).toHaveLength(3);
    expect(rows[0]).toHaveTextContent("checkout: response time went up");
    expect(rows[0]).toHaveTextContent("1.24 s normally at most 410 ms");
    expect(rows[0]).toHaveTextContent("and 2 more together with it");
    expect(screen.getByTestId("anomaly-coverage")).toHaveTextContent(/42 services, sites, hosts and logs are watched\. 3 are still being learned, until/);

    await user.click(screen.getByRole("button", { name: "Over" }));
    await waitFor(() => expect(screen.getAllByTestId("anomaly-row")).toHaveLength(2));
    expect(screen.getByText("the new level is normal now")).toBeInTheDocument();
  });

  it("shows the curve with the normal range, what began with it and why", async () => {
    open(`/anomalies/${MOCK_ANOMALY_IDS.slow}`);
    expect(await screen.findByTestId("anomaly-title")).toHaveTextContent("checkout: response time went up");
    const c = charts.at(-1)!;
    expect(c.series!.map((s) => s.label)).toEqual(["Value", "Normal, at most", "Normal, at least"]);
    expect(c.band).toEqual({ high: "Normal, at most", low: "Normal, at least" });
    expect(c.markers!.map((m) => m.label)).toEqual(["began", "1.4.2 deployed"]);
    expect(screen.getByText(/checkout was deployed shortly before: 1\.4\.2, before that 1\.4\.1/)).toBeInTheDocument();
    expect(screen.getAllByTestId("anomaly-row")).toHaveLength(2);
    expect(screen.getByTestId("anomaly-why")).toHaveTextContent("It began before the others");
    expect(screen.getByRole("link", { name: "Open the incident" })).toHaveAttribute("href", expect.stringContaining("/alerts/incidents/"));
    expect(screen.getByRole("link", { name: "Open the service" })).toHaveAttribute("href", expect.stringContaining("/apm/services/checkout"));
  });

  it("takes an answer that it is normal, once or for good", async () => {
    const user = userEvent.setup();
    const { client } = open(`/anomalies/${MOCK_ANOMALY_IDS.cpu}`);
    await user.click(await screen.findByRole("button", { name: "Never report CPU of web-1" }));
    expect(await screen.findByText("Marked as normal.")).toBeInTheDocument();
    const settings = await client.fetchQuery(anomalySettingsQuery());
    expect(settings.muted.map((m) => `${m.subject.name} ${m.signal}`)).toContain("web-1 cpu");
  });

  it("saves the settings and reports a muted value again", async () => {
    const user = userEvent.setup();
    const { client } = open("/anomalies/settings");
    await user.click(await screen.findByLabelText(/Only big ones/));
    await user.click(screen.getByLabelText("Logs"));
    await user.click(within(screen.getByTestId("anomaly-muted")).getByRole("button", { name: "Report again" }));
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(client.getQueryData(anomalySettingsQuery().queryKey)).toMatchObject({ notify: "big", areas: ["service", "web", "host"], muted: [] }));
  });
});

describe("the words of a sudden change", () => {
  const t = i18n.getFixedT("tr");
  it("writes values the way the language does", () => {
    expect(anomalyValue(23.4, "percent", t, "tr")).toBe("%23,4");
    expect(anomalyValue(320, "per_minute", t, "tr")).toBe("dakikada 320");
    expect(anomalyNormal({ direction: "down", normal_low: 96, normal_high: 420, unit: "count" }, t, "tr")).toBe("normalde en az 96");
  });
  it("names an incident without a rule", () => {
    const inc = { subject: "checkout", value: 820, threshold: null, measure: null, summary: "x", rule_name: "Sudden change",
      change: { anomaly_id: "a", area: "service", signal: "response_time", direction: "up", unit: "ms", normal_low: 100, normal_high: 320, others: 0 } } as unknown as AlertIncident;
    expect(incidentTitle(inc, t, "tr")).toBe("checkout: cevap süresi 820 ms (normalde en çok 320 ms)");
  });
});
