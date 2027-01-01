// Blocking an address at the firewall, through the real routes (docs/contracts/blocking.md, D-178).
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import type { SecurityBlockInput, SecurityFirewallInput } from "@/api/blocking";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { mockBlocking, resetMockBlocking } from "@/mocks/blocking";
import { MOCK_FINDING_IDS, resetMockSecurity } from "@/mocks/security";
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
  return userEvent.setup();
}

/** Records what is sent to a path and lets the mock answer. */
function record<T>(method: "post" | "put", path: string): T[] {
  const seen: T[] = [];
  server.use(
    http[method](`*/api/v1/security/${path}`, async ({ request }) => {
      seen.push((await request.clone().json()) as T);
      return undefined;
    }),
  );
  return seen;
}

const SLOW = { timeout: 10_000 };

beforeEach(() => {
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => undefined, removeEventListener: () => undefined, addListener: () => undefined, removeListener: () => undefined }));
  vi.stubGlobal("scrollTo", () => undefined);
});
afterEach(() => {
  resetMockSecurity();
  resetMockBlocking();
  vi.unstubAllGlobals();
});

describe("blocking an address", () => {
  it("is approved on the finding, for a day, with the password", async () => {
    const sent = record<SecurityBlockInput>("post", "blocks");
    const user = await open(`/security/findings/${MOCK_FINDING_IDS.login}`);
    await user.click(await screen.findByRole("button", { name: "Block address" }, SLOW));
    const form = await screen.findByTestId("block-form");
    expect(within(form).getByLabelText("Address")).toHaveValue("203.0.113.7");
    expect(within(form).getByLabelText("For")).toHaveValue("24");
    await user.click(within(form).getByRole("button", { name: "Block" }));
    expect(sent).toHaveLength(0); // not without the password
    expect(within(form).getByLabelText("Current password")).toHaveFocus();
    await user.selectOptions(within(form).getByLabelText("For"), "1");
    await user.click(within(form).getByRole("checkbox", { name: /Branch office/ }));
    await user.type(within(form).getByLabelText("Current password"), MOCK_PASSWORD);
    await user.click(within(form).getByRole("button", { name: "Block" }));
    await waitFor(() => expect(screen.queryByTestId("block-form")).toBeNull());
    expect(sent).toEqual([
      {
        address: "203.0.113.7", reason: "SSH password login after repeated failures: root from 203.0.113.7", duration_hours: 1, firewall_ids: ["f1000000-0000-4000-8000-000000000001"],
        finding_id: MOCK_FINDING_IDS.login, password: MOCK_PASSWORD,
      },
    ]);
  });

  it("says why an address is refused and does not send it", async () => {
    const sent = record<SecurityBlockInput>("post", "blocks");
    const user = await open(`/security/findings/${MOCK_FINDING_IDS.login}?block=203.0.113.5`);
    const form = await screen.findByTestId("block-form", {}, SLOW);
    expect(await within(form).findByText("This address belongs to one of your hosts. (web-1)")).toBeInTheDocument();
    await user.type(within(form).getByLabelText("Current password"), MOCK_PASSWORD);
    expect(within(form).getByRole("button", { name: "Block" })).toBeDisabled();
    expect(sent).toHaveLength(0);
  });

  it("does not take an address from a link that the finding does not name", async () => {
    await open(`/security/findings/${MOCK_FINDING_IDS.login}?block=198.51.100.66`);
    const form = await screen.findByTestId("block-form", {}, SLOW);
    expect(within(form).getByLabelText("Address")).toHaveValue("203.0.113.7");
    expect(screen.queryByText("198.51.100.66")).toBeNull();
  });
});

describe("the list of blocks", () => {
  it("shows who, why and where, and unblocks", async () => {
    const user = await open("/security/blocks");
    const table = await screen.findByTestId("security-blocks", {}, SLOW);
    expect(table).toHaveTextContent("203.0.113.77");
    expect(table).toHaveTextContent("Tries passwords");
    expect(table).toHaveTextContent("admin@openlog.local");
    expect(within(table).getByTestId("block-target")).toHaveTextContent("EdgeBlocked");
    await user.click(within(table).getByRole("button", { name: "Unblock" }));
    await user.click(within(table).getByRole("button", { name: "Unblock now" }));
    expect(await screen.findByText("No address is blocked.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Past" }));
    expect((await screen.findAllByTestId("block-row")).map((r) => r.textContent)).toEqual([expect.stringContaining("203.0.113.77"), expect.stringContaining("203.0.113.78")]);
  });

  it("renews with another approval", async () => {
    const sent = record<SecurityBlockInput>("post", "blocks");
    const user = await open("/security/blocks");
    await user.click(within(await screen.findByTestId("security-blocks", {}, SLOW)).getByRole("button", { name: "Renew" }));
    const form = await screen.findByTestId("block-form");
    await user.type(within(form).getByLabelText("Current password"), MOCK_PASSWORD);
    await user.click(within(form).getByRole("button", { name: "Renew" }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0]).toMatchObject({ address: "203.0.113.77", renew: true, firewall_ids: ["f1000000-0000-4000-8000-000000000001"] });
  });
});

describe("firewalls", () => {
  it("shows the address of a list once and how old the firewall's copy is", async () => {
    const user = await open("/security/settings");
    const settings = await screen.findByTestId("firewall-settings", {}, SLOW);
    expect(within(settings).getByTestId("last-fetch")).toHaveTextContent(/Last fetched by 192\.0\.2\.1 .*A block starts and ends at the next fetch\./);
    await user.click(within(settings).getByRole("button", { name: "Add a list to fetch" }));
    await user.type(within(settings).getByLabelText("Name"), "Lab");
    await user.click(within(screen.getByTestId("firewall-form")).getByRole("button", { name: "Save" }));
    const address = await screen.findByTestId("feed-address");
    expect(address).toHaveTextContent("/api/v1/public/blocklists/olb_");
    await user.click(within(address).getByRole("button", { name: "Close" }));
    expect(screen.queryByText(/blocklists/)).toBeNull();
  });

  it("keeps the stored key when none is entered, and never shows one", async () => {
    const sent = record<SecurityFirewallInput>("put", "firewalls/:id");
    const user = await open("/security/settings");
    const card = (await screen.findAllByTestId("firewall", {}, SLOW))[0]!;
    await user.click(within(card).getByRole("button", { name: "Edit" }));
    expect(within(card).getByLabelText("API key")).toHaveValue("");
    await user.click(within(card).getByRole("checkbox", { name: /^On/ }));
    await user.click(within(card).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0]).toMatchObject({ kind: "pfsense", url: "https://fw.example.com", alias: "openlog_block", enabled: false, api_key: "" });
  });

  it("names the addresses that stay behind, and saves the protected ones", async () => {
    const user = await open("/security/settings");
    const card = (await screen.findAllByTestId("firewall", {}, SLOW))[0]!;
    await user.click(within(card).getByRole("button", { name: "Remove" }));
    await user.click(within(card).getByRole("button", { name: "Remove, and leave addresses blocked there" }));
    expect(await screen.findByTestId("left-behind")).toHaveTextContent("203.0.113.77");
    const list = screen.getByLabelText("Addresses and ranges, one per line");
    await user.clear(list);
    await user.type(list, "198.51.100.7, 2001:db8::/32");
    await user.click(within(list.closest("form")!).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(mockBlocking().protected).toEqual(["198.51.100.7", "2001:db8::/32"]));
  });
});
