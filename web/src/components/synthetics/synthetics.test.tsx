import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactElement } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import { syntheticResultsQuery } from "@/api/synthetics";
import i18n from "@/i18n";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { MOCK_SYNTHETIC_IDS, resetMockSynthetics } from "@/mocks/synthetics";
import { SyntheticDetail } from "./SyntheticDetail";
import { SyntheticForm } from "./SyntheticForm";
import { SyntheticsList } from "./SyntheticsList";

function renderWithClient(ui: ReactElement) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(<QueryClientProvider client={client}>{ui}</QueryClientProvider>);
}

afterEach(async () => {
  resetMockSynthetics();
  await i18n.changeLanguage("en");
});

describe("Synthetics", () => {
  it("lists checks with their state and uptime, and opens one", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const onOpen = vi.fn();
    renderWithClient(<SyntheticsList onOpen={onOpen} canWrite />);

    const list = await screen.findByTestId("synthetics-list");
    expect(within(list).getByText("Checkout health")).toBeInTheDocument();
    expect(within(list).getByText("Catalog API")).toBeInTheDocument();
    // The catalog check's last run returned 503, the checkout check is healthy.
    expect(within(list).getByText("Up")).toBeInTheDocument();
    expect(within(list).getByText("Down")).toBeInTheDocument();
    // Each row carries the latency sparkline of the last 24 hours.
    expect(within(list).getAllByTestId("sparkline")).toHaveLength(2);

    await user.click(within(list).getByRole("button", { name: "Checkout health" }));
    expect(onOpen).toHaveBeenCalledWith(expect.objectContaining({ id: MOCK_SYNTHETIC_IDS.up }));
  });

  it("creates a check and rejects an unusable URL", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const onSaved = vi.fn();
    renderWithClient(<SyntheticForm onSaved={onSaved} />);

    await user.type(screen.getByLabelText("Name"), "Orders health");
    await user.type(screen.getByLabelText("URL"), "ftp://example.com");
    await user.click(screen.getByRole("button", { name: "Create check" }));
    expect(screen.getByText("Enter an http or https URL without credentials.")).toBeInTheDocument();
    expect(onSaved).not.toHaveBeenCalled();

    await user.clear(screen.getByLabelText("URL"));
    await user.type(screen.getByLabelText("URL"), "https://shop.example.com/orders");
    await user.click(screen.getByRole("button", { name: "Create check" }));

    await vi.waitFor(() => expect(onSaved).toHaveBeenCalled());
    expect(onSaved.mock.calls[0]![0]).toMatchObject({
      name: "Orders health",
      url: "https://shop.example.com/orders",
      method: "GET",
      enabled: true,
      interval_seconds: 300,
    });
  });

  it("names a stored secret header without its value, keeps it, and removes it on request", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const { check } = await new QueryClient().fetchQuery(syntheticResultsQuery(MOCK_SYNTHETIC_IDS.down));
    const onSaved = vi.fn();
    const first = renderWithClient(<SyntheticForm check={check} onSaved={onSaved} />);
    expect(screen.getByTestId("secret-headers")).toHaveTextContent("Authorizationset, value not shown");
    expect(screen.getByLabelText("Request headers")).toHaveValue("X-Api-Version: 2");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await vi.waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
    expect(onSaved.mock.calls[0]![0].secret_headers).toEqual(["Authorization"]);
    first.unmount();

    renderWithClient(<SyntheticForm check={check} onSaved={onSaved} />);
    await user.click(screen.getByRole("button", { name: "Remove the header Authorization" }));
    await user.click(screen.getByRole("button", { name: "Save" }));
    await vi.waitFor(() => expect(onSaved).toHaveBeenCalledTimes(2));
    expect(onSaved.mock.calls[1]![0].secret_headers).toEqual([]);
  });

  // Switching the kind swaps the fields the form asks for and what it validates: a TLS check is about a
  // host, a port and a certificate, and must not carry the URL of a draft that started as HTTP.
  it("creates a TLS certificate check", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const onSaved = vi.fn();
    renderWithClient(<SyntheticForm onSaved={onSaved} />);

    await user.type(screen.getByLabelText("Name"), "Shop certificate");
    await user.type(screen.getByLabelText("URL"), "https://shop.example.com");
    await user.selectOptions(screen.getByLabelText("Check type"), "tls");
    expect(screen.queryByLabelText("URL")).not.toBeInTheDocument();

    await user.type(screen.getByLabelText("Host and port"), "shop.example.com");
    await user.click(screen.getByRole("button", { name: "Create check" }));
    expect(screen.getByText("Enter host:port, e.g. shop.example.com:443.")).toBeInTheDocument();
    expect(onSaved).not.toHaveBeenCalled();

    await user.type(screen.getByLabelText("Host and port"), ":443");
    await user.clear(screen.getByLabelText("Warn before (days)"));
    await user.type(screen.getByLabelText("Warn before (days)"), "30");
    await user.click(screen.getByRole("button", { name: "Create check" }));

    await vi.waitFor(() => expect(onSaved).toHaveBeenCalled());
    expect(onSaved.mock.calls[0]![0]).toMatchObject({
      name: "Shop certificate",
      type: "tls",
      target: "shop.example.com:443",
      tls_warning_days: 30,
      url: "",
    });
  });

  it("creates a DNS check with expected answers", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const onSaved = vi.fn();
    renderWithClient(<SyntheticForm onSaved={onSaved} />);

    await user.type(screen.getByLabelText("Name"), "Shop DNS");
    await user.selectOptions(screen.getByLabelText("Check type"), "dns");
    await user.type(screen.getByLabelText("Hostname"), "shop.example.com");
    await user.selectOptions(screen.getByLabelText("Record"), "AAAA");
    await user.type(screen.getByLabelText("Expected answers"), "2001:db8::1, 2001:db8::2");
    await user.click(screen.getByRole("button", { name: "Create check" }));

    await vi.waitFor(() => expect(onSaved).toHaveBeenCalled());
    expect(onSaved.mock.calls[0]![0]).toMatchObject({
      type: "dns",
      target: "shop.example.com",
      dns_record_type: "AAAA",
      dns_expected: ["2001:db8::1", "2001:db8::2"],
    });
  });

  it("rejects a timeout longer than the interval", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const onSaved = vi.fn();
    renderWithClient(<SyntheticForm onSaved={onSaved} />);

    await user.type(screen.getByLabelText("Name"), "Slow check");
    await user.type(screen.getByLabelText("URL"), "https://shop.example.com/slow");
    await user.clear(screen.getByLabelText("Interval (seconds)"));
    await user.type(screen.getByLabelText("Interval (seconds)"), "30");
    await user.clear(screen.getByLabelText("Timeout (ms)"));
    await user.type(screen.getByLabelText("Timeout (ms)"), "60000");
    await user.click(screen.getByRole("button", { name: "Create check" }));

    expect(screen.getByText("Enter 500 to 60000 milliseconds, not longer than the interval.")).toBeInTheDocument();
    expect(onSaved).not.toHaveBeenCalled();
  });

  it("accepts the 5 second floor and rejects anything below it", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const onSaved = vi.fn();
    renderWithClient(<SyntheticForm onSaved={onSaved} />);

    await user.type(screen.getByLabelText("Name"), "Fast check");
    await user.type(screen.getByLabelText("URL"), "https://shop.example.com/health");
    await user.clear(screen.getByLabelText("Timeout (ms)"));
    await user.type(screen.getByLabelText("Timeout (ms)"), "2000");
    await user.clear(screen.getByLabelText("Interval (seconds)"));
    await user.type(screen.getByLabelText("Interval (seconds)"), "4");
    await user.click(screen.getByRole("button", { name: "Create check" }));
    expect(screen.getByText("Enter 5 to 86400 seconds.")).toBeInTheDocument();
    expect(onSaved).not.toHaveBeenCalled();

    await user.clear(screen.getByLabelText("Interval (seconds)"));
    await user.type(screen.getByLabelText("Interval (seconds)"), "5");
    await user.click(screen.getByRole("button", { name: "Create check" }));
    await vi.waitFor(() => expect(onSaved).toHaveBeenCalled());
    expect(screen.queryByText("Enter 5 to 86400 seconds.")).not.toBeInTheDocument();
  });

  it("shows uptime, latency and the recent failures of a check", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    renderWithClient(<SyntheticDetail id={MOCK_SYNTHETIC_IDS.down} canWrite />);

    expect(await screen.findByTestId("synthetic-detail")).toBeInTheDocument();
    expect(screen.getByTestId("synthetic-tiles")).toBeInTheDocument();
    const failures = screen.getByTestId("synthetic-failures");
    expect(within(failures).getAllByText("HTTP 503, expected 200").length).toBeGreaterThan(0);
    // The failure kind is translated, not shown as the raw enum value.
    expect(within(failures).getAllByText("Status code").length).toBeGreaterThan(0);
    // The schedule row of the built-in location is named.
    expect(within(screen.getByTestId("synthetic-locations")).getByText("openlog server")).toBeInTheDocument();
  });

  it("hands the check to the alert templates, and hides the shortcut without the role", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    const onCreateAlert = vi.fn();
    const { unmount } = renderWithClient(<SyntheticDetail id={MOCK_SYNTHETIC_IDS.down} onCreateAlert={onCreateAlert} />);

    await screen.findByTestId("synthetic-detail");
    await user.click(screen.getByRole("button", { name: "Create alert" }));
    // The id scopes the rule, the name names it: both travel to the templates page.
    expect(onCreateAlert).toHaveBeenCalledWith({ id: MOCK_SYNTHETIC_IDS.down, name: "Catalog API" });
    unmount();

    // A role that may not write alerts gets no shortcut: the page passes no callback.
    renderWithClient(<SyntheticDetail id={MOCK_SYNTHETIC_IDS.down} canWrite />);
    await screen.findByTestId("synthetic-detail");
    expect(screen.queryByRole("button", { name: "Create alert" })).not.toBeInTheDocument();
  });

  it("Turkish check states and failure kinds", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    await i18n.changeLanguage("tr");
    renderWithClient(<SyntheticsList onOpen={vi.fn()} />);

    const list = await screen.findByTestId("synthetics-list");
    expect(within(list).getByText("Çalışıyor")).toBeInTheDocument();
    expect(within(list).getByText("Çalışmıyor")).toBeInTheDocument();
    expect(within(list).getByText("Çalışma oranı")).toBeInTheDocument();
  });
});
