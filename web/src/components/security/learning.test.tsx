// What the rules learn and what is expected, through the real routes. Names come from the hosts, so they have to stay text.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { HOST_IDS } from "@/mocks/fixtures";
import { MOCK_FINDING_IDS, resetMockSecurity } from "@/mocks/security";
import { mockExpected, mockLearningEnds, resetMockLearning } from "@/mocks/security-learning";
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
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => undefined, removeEventListener: () => undefined, addListener: () => undefined, removeListener: () => undefined }));
  vi.stubGlobal("scrollTo", () => undefined);
});
afterEach(() => {
  resetMockSecurity();
  resetMockLearning();
  vi.unstubAllGlobals();
});

it("says above the findings which rules are still silent, and about which hosts nothing is known", async () => {
  await open("/security/findings");
  const notice = await screen.findByTestId("learning-notice", {}, LONG);
  expect(notice).toHaveTextContent(/2 rules are still learning.*SSH login from a new source, Unexpected use of sudo\. The other 2 rules report from the start/);
  expect(notice).toHaveTextContent("1 host with an agent sends no system log");
});

it("does not go on about hosts without a log once nothing learns and there are findings", async () => {
  const { router, user } = await open("/security/learning");
  await user.click(await screen.findByRole("button", { name: "End learning for all rules" }, LONG));
  await user.click(screen.getByRole("button", { name: "Yes, report everything new" }));
  await waitFor(() => expect(mockLearningEnds()).toEqual(["/"]));
  await router.navigate({ to: "/security/findings" });
  await screen.findByTestId("security-findings", {}, LONG);
  expect(screen.queryByTestId("learning-notice")).toBeNull();
});

it("says nothing when the server is older than this", async () => {
  server.use(http.get("/api/v1/security/learning", () => HttpResponse.json({ error: { code: "not_found", message: "no such endpoint" } }, { status: 404 })));
  await open("/security/findings");
  await screen.findByTestId("security-findings", {}, LONG);
  expect(screen.queryByTestId("learning-notice")).toBeNull();
});

it("shows a rule's state, ends the learning after a second look and switches to strict mode", async () => {
  const { user } = await open("/security/learning");
  const rows = () => screen.getAllByTestId("learning-rule");
  await screen.findAllByTestId("learning-rule", {}, LONG);
  const sudo = () => rows().find((r) => within(r).queryByText("Unexpected use of sudo"))!;
  expect(within(sudo()).getByTestId("rule-learning")).toHaveAttribute("data-state", "learning");
  expect(screen.getByText("Alerts for the allowlist are off.")).toBeInTheDocument();

  await user.click(within(sudo()).getByRole("button", { name: "End learning now" }));
  expect(mockLearningEnds()).toEqual([]);
  await user.click(within(sudo()).getByRole("button", { name: "Yes, report everything new" }));
  await waitFor(() => expect(within(sudo()).getByTestId("rule-learning")).toHaveAttribute("data-state", "learned"));
  expect(mockLearningEnds()).toEqual(["openlog.sudo-new-user/"]);

  await user.click(within(sudo()).getByRole("switch"));
  const severity = await within(sudo()).findByLabelText("Severity");
  expect(severity).toHaveValue("medium");
  await user.selectOptions(severity, "high");
  await waitFor(() => expect(within(sudo()).getByLabelText("Severity")).toHaveValue("high"));
  expect(within(sudo()).getByTestId("rule-learning")).toHaveAttribute("data-state", "strict");
});

it("lists what was learned as text, removes an entry and makes one expected", async () => {
  const { user } = await open("/security/learning");
  await screen.findByText("<b>mallory</b> @ 203.0.113.9", {}, LONG);
  expect(screen.getByText("user not recorded", { exact: false }).closest("tr")).toHaveTextContent("Reported when it was new");
  const row = (text: string) => screen.getByText(text).closest("tr")!;
  await user.click(within(row("<b>mallory</b> @ 203.0.113.9")).getByRole("button", { name: "Remove" }));
  await user.click(within(row("<b>mallory</b> @ 203.0.113.9")).getByRole("button", { name: "Remove, report it again" }));
  await waitFor(() => expect(screen.queryByText("<b>mallory</b> @ 203.0.113.9")).toBeNull());

  await user.click(within(row("ada @ 192.0.2.10")).getByRole("button", { name: "Expected" }));
  const form = screen.getByTestId("expected-form");
  await user.click(within(form).getByRole("button", { name: "Use 192.0.2.0/24" }));
  await user.click(within(form).getByRole("button", { name: "Mark as expected" }));
  expect(mockExpected()).toHaveLength(0); // without a reason
  await user.type(within(form).getByLabelText("Reason"), "office");
  await user.click(within(form).getByRole("button", { name: "Mark as expected" }));
  await waitFor(() => expect(mockExpected()[0]).toMatchObject({ kind: "ssh_login", user: "ada", network: "192.0.2.0/24", host_id: HOST_IDS.web, reason: "office", expires_at: null }));
  expect(await screen.findByTestId("expected-row")).toHaveTextContent("ada @ 192.0.2.0/24");
});

it("imports lines only after it has shown what they mean", async () => {
  const { user } = await open("/security/learning");
  await user.click(await screen.findByRole("button", { name: "Import logins" }, LONG));
  const form = screen.getByTestId("expected-import");
  const lines = within(form).getByLabelText("Lines of user, network and host");
  await user.type(lines, "ada,192.0.2.0/24,nowhere");
  await user.type(within(form).getByLabelText("Reason"), "list");
  await user.click(within(form).getByRole("button", { name: "Check the lines" }));
  expect(await within(form).findByTestId("import-errors")).toHaveTextContent("Line 1: no host is called nowhere");
  await user.clear(lines);
  await user.type(lines, "ada,192.0.2.0/24,web-1");
  await user.click(within(form).getByRole("button", { name: "Check the lines" }));
  expect(await within(form).findByTestId("import-preview")).toHaveTextContent("ada @ 192.0.2.0/24");
  expect(mockExpected()).toHaveLength(0);
  await user.click(within(form).getByRole("button", { name: "Save them" }));
  await waitFor(() => expect(mockExpected()).toHaveLength(1));
});

it("marks a finding as expected, with the scope a person chooses", async () => {
  const { user } = await open(`/security/findings/${MOCK_FINDING_IDS.sudo}`);
  await user.click(await screen.findByRole("button", { name: "This is expected" }, LONG));
  const form = screen.getByTestId("expected-form");
  expect(within(form).getByLabelText("Command")).toHaveValue("/usr/bin/psql -c 'select 1'");
  await user.click(within(form).getByRole("button", { name: "Every command" }));
  await user.selectOptions(within(form).getByLabelText("Host"), "All hosts");
  await user.type(within(form).getByLabelText("Reason"), "the DBA");
  await user.click(within(form).getByRole("button", { name: "Mark as expected" }));
  await waitFor(() => expect(mockExpected()[0]).toMatchObject({ kind: "sudo", user: "alice", target_user: "postgres", command: "", host_id: "", origin: "finding" }));
  await waitFor(() => expect(screen.queryByRole("button", { name: "This is expected" })).toBeNull());
});

it("does not offer it on a finding about something else", async () => {
  await open(`/security/findings/${MOCK_FINDING_IDS.login}`);
  await screen.findByTestId("security-finding", {}, LONG);
  expect(screen.queryByRole("button", { name: "This is expected" })).toBeNull();
});

it("says it on the page of a host and ends it there", async () => {
  const { user } = await open(`/hosts/${HOST_IDS.web}?tab=security`);
  const list = await screen.findByTestId("host-learning", {}, LONG);
  expect(list).toHaveTextContent(/SSH login from a new source\s*Learning\s*until/);
  await user.click(screen.getByRole("button", { name: "End learning here" }));
  await user.click(screen.getByRole("button", { name: "Yes, report everything new" }));
  await waitFor(() => expect(mockLearningEnds()).toEqual([`/${HOST_IDS.web}`]));
  await waitFor(() => expect(screen.getByTestId("host-learning")).toHaveTextContent("ended by a person on"));
});
