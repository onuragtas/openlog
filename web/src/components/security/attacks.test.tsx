// Attacks, what is known about a finding and its addresses, and the settings behind both, through the real routes (D-174).
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import { addressOwner, attackStatuses, parseAttackStatus } from "@/lib/security";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { MOCK_ATTACK_ID, MOCK_FINDING_IDS, resetMockSecurity } from "@/mocks/security";
import { resetMockAttacks, setMockTelegram, useMockTelegramCode as sendCode } from "@/mocks/security-attacks";
import { server } from "@/mocks/server";
import { routeTree } from "@/router";

async function open(url: string) {
  await login(MOCK_EMAIL, MOCK_PASSWORD);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient: client }, history: createMemoryHistory({ initialEntries: [url] }), defaultPreload: "intent", defaultPreloadStaleTime: 0 });
  render(
    <ThemeProvider>
      <QueryClientProvider client={client}>
        <RouterProvider router={router as never} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
  return { router, user: userEvent.setup() };
}
const slow = { timeout: 10_000 };

beforeEach(() => {
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => undefined, removeEventListener: () => undefined, addListener: () => undefined, removeListener: () => undefined }));
  vi.stubGlobal("scrollTo", () => undefined);
});
afterEach(() => {
  resetMockSecurity();
  resetMockAttacks();
  vi.unstubAllGlobals();
});

describe("attacks", () => {
  it("lists them, opens one and acknowledges all of its findings", async () => {
    const { router, user } = await open("/security/findings");
    await user.click(await screen.findByRole("link", { name: "Attacks" }, slow));
    const rowOf = await screen.findByTestId("attack-row", {}, slow);
    expect(within(screen.getByRole("navigation", { name: "Security sections" })).getByRole("link", { name: "Findings" })).toHaveAttribute("data-status", "active");
    expect(within(screen.getByRole("navigation", { name: "Pages: Findings" })).getAllByRole("link").map((l) => l.textContent)).toEqual(["Findings", "Attacks", "Accepted risks", "Blocked addresses"]);
    expect(rowOf).toHaveTextContent("2 of 2 open");
    expect(rowOf).toHaveTextContent("Access · Execution");
    await user.click(within(rowOf).getByRole("link"));
    expect(router.state.location.pathname).toBe(`/security/attacks/${MOCK_ATTACK_ID}`);
    const view = await screen.findByTestId("security-attack", {}, slow);
    expect(screen.getByTestId("attack-raised")).toHaveTextContent("it is on several hosts, it combines access, execution or network");
    expect(within(screen.getByTestId("attack-timeline")).getAllByRole("listitem").length).toBeGreaterThan(2);
    await user.click(within(view).getByRole("button", { name: "Acknowledge all" }));
    await waitFor(() => expect(within(view).queryByRole("button", { name: "Acknowledge all" })).toBeNull());
    expect(within(screen.getByTestId("attack-findings")).queryByText("Open")).toBeNull();
    await user.click(within(view).getByRole("button", { name: "Resolve all" }));
    await user.click(within(view).getByRole("button", { name: "Resolve every finding" }));
    expect(await within(view).findByRole("button", { name: "Reopen all" })).toBeInTheDocument();
  });

  it("says so when the server is older", async () => {
    server.use(http.get("*/api/v1/security/attacks", () => HttpResponse.json({ error: { code: "not_found", message: "not found" } }, { status: 404 })));
    await open("/security/attacks");
    expect(await screen.findByText(/does not offer this yet/, {}, slow)).toBeInTheDocument();
  });

  it("reads the filter of the address", () => {
    expect(attackStatuses(parseAttackStatus("nonsense"))).toBe("open,acknowledged");
    expect(attackStatuses(parseAttackStatus("all"))).toBeUndefined();
    expect(attackStatuses(parseAttackStatus("resolved"))).toBe("resolved");
  });
});

describe("a finding", () => {
  it("shows what was known and whose the addresses are, as text", async () => {
    await open(`/security/findings/${MOCK_FINDING_IDS.login}`);
    const known = await screen.findByTestId("finding-context", {}, slow);
    expect(known).toHaveTextContent("Remote address203.0.113.7");
    expect(known).toHaveTextContent("from_a_newer_server<u>new</u>");
    const addresses = screen.getByTestId("finding-addresses");
    expect(addresses).toHaveTextContent("Criminal network: Spamhaus DROP");
    expect(addresses).toHaveTextContent("<i>host</i>.example.net · AS64500 EXAMPLE-NET · NL");
    expect(addresses).toHaveTextContent("AbuseIPDB score 87 of 100");
    expect(addresses).toHaveTextContent("One of your hosts: db-1.shop.internal");
    expect(screen.getByTestId("finding-attack")).toBeInTheDocument();
  });

  it("has neither from an older server", async () => {
    await open(`/security/findings/${MOCK_FINDING_IDS.image}`);
    await screen.findByTestId("security-finding", {}, slow);
    expect(screen.queryByTestId("finding-context")).toBeNull();
    expect(screen.queryByTestId("finding-addresses")).toBeNull();
    expect(screen.queryByTestId("finding-attack")).toBeNull();
  });

  it("writes an owner in one line", () => {
    const a = { address: "192.0.2.1", public: true, hostname: "", asn: 0, network: "", network_name: "", country: "", lists: [], host: null, scanner: false, report: null, checked_at: null };
    expect(addressOwner(a)).toBe("");
    expect(addressOwner({ ...a, asn: 64500, network_name: "EXAMPLE", country: "NL" })).toBe("AS64500 EXAMPLE · NL");
  });
});

describe("settings", () => {
  it("stores an AbuseIPDB key and never shows it", async () => {
    const sent: unknown[] = [];
    server.use(
      http.put("*/api/v1/security/addresses", async ({ request }) => {
        sent.push(await request.clone().json());
        return undefined;
      }),
    );
    const { user } = await open("/security/settings");
    const form = await screen.findByTestId("address-settings", {}, slow);
    const key = "a1".repeat(40);
    await user.type(within(form).getByLabelText("AbuseIPDB key (optional)"), key);
    await user.click(within(form).getByRole("button", { name: "Save" }));
    expect(await within(form).findByText(/Set by/)).toBeInTheDocument();
    expect(sent[0]).toEqual({ lookups: true, abuseipdb_key: key });
    expect(within(form).getByLabelText("AbuseIPDB key (optional)")).toHaveValue("");
    await user.click(within(form).getByRole("checkbox", { name: /Look up public addresses/ }));
    await user.click(within(form).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(sent[1]).toEqual({ lookups: false }));
    expect(screen.getByTestId("address-lists")).toHaveTextContent("The last download failed, the stored list stays in use: HTTP 503");
  });

  it("links a Telegram account with a code", async () => {
    const { user } = await open("/security/settings");
    const links = await screen.findByTestId("telegram-links", {}, slow);
    expect(links).toHaveTextContent("<b>@grace</b>");
    expect(links).toHaveTextContent("May not change findings");
    await user.click(screen.getByRole("button", { name: "Link my Telegram account" }));
    expect(await screen.findByTestId("telegram-code")).toHaveTextContent("/link ABCDE-23456");
    expect(screen.getByTestId("telegram-code")).toHaveTextContent("@openlog_ops_bot");
    sendCode();
    expect(await screen.findByText("Your Telegram account is linked.", {}, slow)).toBeInTheDocument();
    expect(screen.queryByTestId("telegram-code")).toBeNull();
  });

  it("says where buttons are switched on, and why a bot is not read", async () => {
    setMockTelegram({ channels: [{ id: "c", name: "Ops", bot: "", listening: false, last_poll_at: null, error: "another program reads the updates of this bot", ignored: 0 }], links: [] });
    await open("/security/settings");
    expect(await screen.findByTestId("telegram-channels", {}, slow)).toHaveTextContent("Another program reads this bot too.");
    expect(screen.getByTestId("telegram-own-bot")).toHaveTextContent("@BotFather");
    expect(screen.getByRole("button", { name: "Link my Telegram account" })).toBeDisabled();
    expect(screen.getByTestId("telegram-channels")).toHaveTextContent("Not reading the bot");
  });
});
