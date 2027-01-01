// Watching the watcher through the real routes (docs/contracts/security-operations.md, D-185). Names and lines come from hosts and have to stay text.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { MOCK_FINDING_IDS, mockPortFinding, mockSecuritySettings, resetMockSecurity } from "@/mocks/security";
import { MOCK_CHANGE_IDS, mockOperations, resetMockOperations } from "@/mocks/security-operations";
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
  resetMockOperations();
  vi.unstubAllGlobals();
});

it("warns when nobody is told, and links what waits to where it is set up", async () => {
  const { router, user } = await open("/security/coverage");
  expect(await screen.findByTestId("no-channel", {}, LONG)).toHaveTextContent("Nobody is told when something is found");
  const areas = within(screen.getByTestId("areas-todo"));
  expect(areas.getByText("Outbound connections").closest("li")).toHaveTextContent(/Off.*Somebody switched it off/);
  expect(screen.getByTestId("areas-optional")).toHaveTextContent("from_a_newer_server"); // one this console does not know
  expect(screen.getAllByTestId("coverage-host")[0]).toHaveTextContent("worker-1");
  expect(screen.getByTestId("silent-hosts")).toHaveTextContent("openlog-infra-agent -configure -system-log on");
  expect(screen.getByTestId("techniques")).toHaveTextContent("T1059.004");
  expect(screen.getByTestId("quiet-rules")).toHaveTextContent("The data it reads does not arrive.");
  await user.click(areas.getByRole("button", { name: "Set up: Outbound connections" }));
  await waitFor(() => expect(router.state.location.pathname).toBe("/security/outbound"));
});

it("has no warning when a channel gets the messages", async () => {
  mockOperations().channels = 1;
  await open("/security/coverage");
  await screen.findByTestId("areas-on", {}, LONG);
  expect(screen.queryByTestId("no-channel")).toBeNull();
});

it("shows who weakened the protection first when a message links to it, and undoes it", async () => {
  const { user } = await open(`/security/coverage?change=${MOCK_CHANGE_IDS.rule}`);
  const rows = await screen.findAllByTestId("protection-change", {}, LONG);
  expect(rows[0]).toHaveAttribute("aria-current", "true");
  expect(rows[0]).toHaveTextContent(/Rule switched off: SSH password login after repeated failures.*admin@openlog\.local · 192\.0\.2\.14.*2 channels were told/);
  expect(rows[1]).toHaveTextContent(/<b>ops<\/b>.*API key terraform.*Nobody was told.*Cannot be undone here/);
  await user.click(within(rows[0]!).getByRole("button", { name: "Undo" }));
  await user.click(screen.getByRole("button", { name: "Yes, restore it" }));
  await waitFor(() => expect(screen.getAllByTestId("protection-change")[0]).toHaveTextContent("Undone"));
});

it("says what an exception would accept before it is saved, and warns about a wide one", async () => {
  const { user } = await open("/security/exceptions");
  await user.click(await screen.findByRole("button", { name: "Add an exception" }, LONG));
  const form = within(screen.getByTestId("pattern-form"));
  await user.type(form.getByLabelText("Rule"), "openlog.sudo-*");
  await waitFor(() => expect(form.getByTestId("pattern-preview")).toHaveTextContent("2 open findings would be accepted."), LONG);
  expect(form.getByTestId("pattern-wide")).toBeVisible();
  await user.type(form.getByLabelText("Reason"), "CI does this");
  await user.click(form.getByRole("button", { name: "30 days" }));
  await user.click(form.getByRole("button", { name: "Accept" }));
  const row = await screen.findByTestId("exception-pattern", {}, LONG);
  expect(row).toHaveTextContent(/All hosts · everything the rule finds.*CI does this.*covers 2 findings/);
  await user.click(within(row).getByRole("button", { name: "End" }));
  await user.click(screen.getByRole("button", { name: "End it and reopen its findings" }));
  await waitFor(() => expect(mockOperations().patterns[0]!.end_reason).toBe("revoked"));
});

it("marks a new port as expected on every host", async () => {
  const { user } = await open(`/security/findings/${mockPortFinding()}`);
  await user.click(await screen.findByRole("button", { name: "This is expected" }, LONG));
  await user.click(screen.getByRole("radio", { name: "On every host" }));
  await user.click(screen.getByRole("button", { name: "Mark as expected" }));
  await waitFor(() => expect(mockOperations().allowed).toEqual([{ id: MOCK_FINDING_IDS.sudo, every_host: true, note: "" }]));
});

it("lists the known ports, and expects a learned one", async () => {
  const { user } = await open("/security/learning");
  const rows = await screen.findAllByTestId("known-port", {}, LONG);
  expect(rows[2]).toHaveTextContent(/tcp > 32767.*postgres.*db-1/);
  await user.click(within(rows[1]!).getByRole("button", { name: "Expected" }));
  const form = within(screen.getByTestId("port-form"));
  expect(form.getByLabelText("Port")).toHaveValue(443);
  await user.selectOptions(form.getByLabelText("Host"), "All hosts");
  await user.click(form.getByRole("button", { name: "Mark as expected" }));
  await waitFor(() => expect(mockOperations().ports[0]).toMatchObject({ host_id: "", port: 443, state: "expected" }));
  await user.click(within(screen.getAllByTestId("known-port")[0]!).getByRole("button", { name: "Remove" }));
  expect(screen.getByRole("button", { name: "Remove; hosts that learned it keep it" })).toBeVisible();
});

it("pages the kept log with the end of the first page", async () => {
  const asked: URLSearchParams[] = [];
  server.events.on("request:start", ({ request }) => void (request.url.includes("/security/log") && asked.push(new URL(request.url).searchParams)));
  const { user } = await open("/security/log");
  expect(await screen.findByTestId("security-log", {}, LONG)).toHaveTextContent("invalid user <b>oracle</b> from");
  expect(screen.getByText(/Kept for 90 days/)).toBeVisible();
  await user.click(screen.getByRole("button", { name: "Older" }));
  await waitFor(() => expect(screen.getByRole("button", { name: "Older" })).toBeDisabled());
  expect(asked.at(-1)!.get("offset")).toBe("100");
  expect(asked.at(-1)!.get("to")).toBeTruthy();
  server.events.removeAllListeners();
});

it("saves the new settings, and leaves out what an older server does not know", async () => {
  const { user } = await open("/security/settings");
  const form = within(await screen.findByTestId("security-settings", {}, LONG));
  await user.click(form.getByLabelText("Send it also when nothing is new"));
  await user.selectOptions(form.getByLabelText("Language"), "tr");
  await user.type(form.getByLabelText("Account names"), "svc-old, svc-archive");
  await user.clear(form.getByLabelText("Days"));
  await user.type(form.getByLabelText("Days"), "120");
  await user.click(form.getByRole("button", { name: "Save settings" }));
  await waitFor(() => expect(mockSecuritySettings()).toMatchObject({ digest_daily: true, language: "tr", decoy_users: ["svc-old", "svc-archive"], log_keep_days: 120 }));
});

it("does not ask an older server for what it lacks", async () => {
  const { fix_days, channel_ids, digest_enabled, digest_hour, digest_timezone } = mockSecuritySettings();
  const old = { fix_days, channel_ids, digest_enabled, digest_hour, digest_timezone };
  let sent: unknown;
  server.use(
    http.get("/api/v1/security/settings", () => HttpResponse.json(old)),
    http.put("/api/v1/security/settings", async ({ request }) => HttpResponse.json((sent = await request.json()) as object)),
  );
  const { user } = await open("/security/settings");
  const form = within(await screen.findByTestId("security-settings", {}, LONG));
  expect(form.queryByLabelText("Account names")).toBeNull();
  await user.click(form.getByRole("button", { name: "Save settings" }));
  await waitFor(() => expect(sent).toEqual(old));
});

it("shows what an import would do before anything is saved", async () => {
  const { user } = await open("/security/settings");
  const form = within(await screen.findByTestId("security-import", {}, LONG));
  const box = form.getByLabelText("Or paste it here");
  await user.click(box);
  await user.paste("{");
  expect(form.getByText("This is not valid JSON.")).toBeVisible();
  await user.clear(box);
  await user.paste(JSON.stringify({ format: "openlog-security-import", version: 1, ports: [{ port: 9100, program: "/x" }, { port: 1, program: "/y", host: "nope" }] }));
  await user.click(form.getByRole("button", { name: "Check the file" }));
  const report = await form.findByTestId("import-report");
  expect(report).toHaveTextContent(/Nothing is saved yet.*Expected ports: 1.*1 entry is wrong.*Expected ports, entry 2: no host is called nope/);
  expect(mockOperations().imported).toHaveLength(0);
  await user.click(form.getByRole("button", { name: "Save these entries" }));
  await waitFor(() => expect(mockOperations().imported).toHaveLength(1));
});
