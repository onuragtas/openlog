// The page of the machines without an agent through the real routes: what a machine wrote stays text, and a decision says what it needs.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import type { MachineDecision } from "@/api/machines";
import { ignoreUntil, installName, installTarget } from "@/lib/machines";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD, setMockRole } from "@/mocks/account";
import { mockMachines, resetMockMachines } from "@/mocks/machines";
import { server } from "@/mocks/server";
import { routeTree } from "@/router";

async function open(path = "/inventory/machines") {
  await login(MOCK_EMAIL, MOCK_PASSWORD);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient: client }, history: createMemoryHistory({ initialEntries: [path] }) });
  render(
    <ThemeProvider>
      <QueryClientProvider client={client}>
        <RouterProvider router={router as never} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
  return userEvent.setup();
}

beforeEach(() => {
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => undefined, removeEventListener: () => undefined, addListener: () => undefined, removeListener: () => undefined }));
  vi.stubGlobal("scrollTo", () => undefined);
});
afterEach(() => {
  resetMockMachines();
  setMockRole("owner");
  vi.unstubAllGlobals();
});

describe("machines without an agent", () => {
  it("shows what was seen and says how sure a guess is", async () => {
    await open();
    const rows = await screen.findAllByTestId("machine-row");
    expect(rows).toHaveLength(4); // the one with an agent is not among them
    const row = (address: string) => rows.find((r) => within(r).queryByText(address))!;
    const build = row("10.0.0.50");
    expect(build).toHaveTextContent("Also seen at 10.0.0.9");
    expect(build).toHaveTextContent("SSH says: SSH-2.0-OpenSSH_9.2p1 Debian-2");
    expect(build).toHaveTextContent("Page title: <b>Build</b>");
    expect(build.querySelector("b")).toBeNull();
    expect(build).toHaveTextContent("Scanner in 10.0.0.0/24");
    expect(within(build).getByRole("link", { name: "Show the install command" })).toHaveAttribute("href", "/add-data/linux?hostName=build-7");
    expect(row("10.0.0.1")).toHaveTextContent("Possibly Network device");
    expect(row("10.0.0.1")).toHaveTextContent("There is no openlog agent for this kind of system.");
    expect(row("10.0.0.77")).toHaveTextContent("Not known");
    expect(row("10.0.0.77")).toHaveTextContent("Made-up hardware address");
    expect(row("10.0.0.90")).toHaveTextContent("printer of the landlord");
    expect(screen.getByRole("button", { name: /^All\s*4$/ })).toHaveAttribute("aria-pressed", "true");
  });

  it("asks why a machine cannot have an agent, and until when it is ignored", async () => {
    const sent: MachineDecision[] = [];
    server.use(
      http.put("*/api/v1/machines/state", async ({ request }) => {
        sent.push((await request.clone().json()) as MachineDecision);
        return undefined;
      }),
    );
    const user = await open();
    await user.click(await screen.findByRole("checkbox", { name: "Select 10.0.0.1" }));
    await user.click(screen.getByRole("checkbox", { name: "Select 10.0.0.77" }));
    const form = screen.getByTestId("machine-decision");
    await user.selectOptions(within(form).getByLabelText("What happens with 2 machines?"), "cannot_install");
    expect(within(form).getByRole("button", { name: "Apply" })).toBeDisabled();
    await user.type(within(form).getByLabelText("Why it cannot have one"), "closed system");
    await user.click(within(form).getByRole("button", { name: "Apply" }));
    await waitFor(() => expect(sent).toHaveLength(1));
    const ids = mockMachines().machines.filter((m) => ["10.0.0.1", "10.0.0.77"].includes(m.address)).map((m) => m.id);
    expect(sent[0]).toMatchObject({ state: "cannot_install", reason: "closed system" });
    expect([...sent[0]!.ids].sort()).toEqual(ids.sort());
    await waitFor(() => expect(screen.queryByTestId("machine-decision")).toBeNull());

    await user.click(await screen.findByRole("button", { name: /^New\s*1$/ }));
    await user.click(await screen.findByRole("checkbox", { name: "Select all on this page" }));
    const again = screen.getByTestId("machine-decision");
    await user.selectOptions(within(again).getByLabelText("What happens with 1 machine?"), "ignored");
    expect(within(again).getByRole("button", { name: "Apply" })).toBeDisabled();
    const year = new Date().getFullYear();
    await user.type(within(again).getByLabelText("Ignore until"), `${year + 1}-01-15`);
    // More than a year ahead is for the server to refuse; the form only wants a date to come.
    await user.click(within(again).getByRole("button", { name: "Apply" }));
    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]!.until).toBe(new Date(`${year + 1}-01-15T23:59:59`).toISOString());
  });

  it("switches the finding on and lists hosts without the sensor", async () => {
    const user = await open();
    const panel = await screen.findByTestId("discovery-status");
    expect(panel).toHaveTextContent("2 hosts reported their neighbours");
    await user.click(within(panel).getByRole("checkbox"));
    await waitFor(() => expect(mockMachines().discovery.alert_new).toBe(true));
    expect(await within(panel).findByText(/Learning until/)).toBeInTheDocument();
    const list = await screen.findByTestId("hosts-without-sensor");
    expect(list).toHaveTextContent("1 of 4 Linux hosts");
    expect(within(list).getByRole("link", { name: "Show the install command" })).toHaveAttribute("href", "/add-data/security/sensor");
  });

  it("lets a viewer read and not decide", async () => {
    setMockRole("viewer");
    await open();
    expect(await screen.findAllByTestId("machine-row")).toHaveLength(4);
    expect(screen.queryByRole("checkbox")).toBeNull();
    expect(screen.queryByTestId("hosts-without-sensor")).toBeNull();
  });

  it("is found from the inventory search", async () => {
    const user = await open("/inventory");
    await user.click(await screen.findByRole("link", { name: "Machines without an agent" }));
    expect(await screen.findAllByTestId("machine-row")).not.toHaveLength(0);
  });
});

// The same values as mobile/test/machines_test.dart.
describe("machine rules", () => {
  it("chooses the installation by the guess", () => {
    const of = (system: string | null) => installTarget({ guess: system ? { system: system as never, certainty: "likely", reason: "ports", detail: "" } : null });
    expect([null, "linux", "windows", "freebsd", "network_device", "printer"].map(of)).toEqual(["linux", "linux", "windows", null, null, null]);
    expect(["", "db-1", "db-1.example.com"].map((name) => installName({ name }))).toEqual(["", "db-1", "db-1"]);
  });
  it("ignores until the end of a day to come", () => {
    const now = new Date("2027-01-10T12:00:00").getTime();
    expect(ignoreUntil("2027-01-09", now)).toBeNull();
    expect(ignoreUntil("", now)).toBeNull();
    expect(ignoreUntil("2027-01-10", now)).toBe(new Date("2027-01-10T23:59:59").toISOString());
  });
});
