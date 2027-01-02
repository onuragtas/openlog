// The Security area through the real routes: what the address holds, what reaches the server and what a role may see. The texts of a
// finding are chosen by attackers, so several tests check that they stay text.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import { refreshActiveQueries } from "@/lib/auto-refresh";
import { dateInDays } from "@/lib/security";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD, setMockRole } from "@/mocks/account";
import { mockFindingViews, mockSecuritySettings, MOCK_FINDING_IDS, resetMockSecurity } from "@/mocks/security";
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
  return { client, router, user: userEvent.setup() };
}

/** Records the requests to the findings list and lets the mock answer them. */
function recordLists() {
  const seen: URLSearchParams[] = [];
  server.use(
    http.get("*/api/v1/security/findings", ({ request }) => {
      seen.push(new URL(request.url).searchParams);
      return undefined;
    }),
  );
  return seen;
}

const last = <T,>(xs: T[]): T => xs[xs.length - 1]!;

beforeEach(() => {
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => undefined, removeEventListener: () => undefined, addListener: () => undefined, removeListener: () => undefined }));
  vi.stubGlobal("scrollTo", () => undefined);
});
afterEach(() => {
  resetMockSecurity();
  vi.unstubAllGlobals();
});

describe("findings list", () => {
  it("starts with what needs work, most severe first, and keeps the filters in the address", async () => {
    const seen = recordLists();
    const { router, user } = await open("/security/findings");
    const table = await screen.findByTestId("security-findings", {}, { timeout: 10_000 });
    expect(seen[0]!.get("status")).toBe("open,acknowledged");
    expect(seen[0]!.get("sort")).toBe("severity");
    expect(seen[0]!.get("dir")).toBe("desc");
    expect(within(table).getAllByTestId("finding-row")[0]!).toHaveTextContent("SSH password login after repeated failures");
    expect(screen.queryByText("PermitRootLogin is enabled")).toBeNull();
    expect(router.state.location.search).not.toHaveProperty("status");

    await user.selectOptions(screen.getByLabelText("Status"), "accepted");
    expect(await screen.findByText("PermitRootLogin is enabled")).toBeInTheDocument();
    expect(router.state.location.search).toMatchObject({ status: "accepted" });
    expect(last(seen).get("status")).toBe("accepted");

    await user.selectOptions(screen.getByLabelText("Status"), "all");
    await user.click(within(screen.getByTestId("security-summary")).getByRole("button", { name: /^Overdue/ }));
    await waitFor(() => expect(last(seen).get("overdue")).toBe("true"));
    expect(last(seen).has("status")).toBe(false);
    expect(router.state.location.search).toMatchObject({ status: "all", overdue: true });
  });

  it("opens on the filters of a link and sorts on the server", async () => {
    const seen = recordLists();
    const { user } = await open("/security/findings?severity=high&source=image-scan&q=libexample");
    await screen.findByText("libexample 1.2.3 is affected by CVE-2026-0001");
    expect(Object.fromEntries(seen[0]!)).toMatchObject({ severity: "high", source: "image-scan", q: "libexample" });
    expect(screen.getByRole("searchbox")).toHaveValue("libexample");
    await user.click(screen.getByRole("button", { name: "Fix by" }));
    await waitFor(() => expect(last(seen).get("sort")).toBe("due"));
    expect(last(seen).get("dir")).toBe("asc");
  });

  it("acknowledges several and says how many were skipped", async () => {
    const { user } = await open("/security/findings");
    await screen.findByTestId("security-findings");
    // Four open findings and one that is acknowledged already, which the server leaves out.
    await user.click(screen.getByLabelText("Select every finding on this page"));
    const bar = screen.getByTestId("bulk-actions");
    expect(bar).toHaveTextContent("5 selected");
    await user.click(within(bar).getByRole("button", { name: "Acknowledge" }));
    const result = await screen.findByTestId("bulk-result");
    expect(result).toHaveTextContent("4 findings acknowledged. 1 was skipped because its status does not allow this change.");
    expect(screen.queryByTestId("bulk-actions")).toBeNull();
    await waitFor(() => expect(within(screen.getByTestId("security-findings")).getAllByText("Acknowledged")).toHaveLength(5));
  });

  it("asks before it resolves several, and takes it back", async () => {
    const { user } = await open("/security/findings");
    const statuses = async () => within(await screen.findByTestId("security-findings")).getAllByTestId("finding-row").map((r) => within(r).getAllByRole("cell")[3]!.textContent);
    const before = await statuses();
    await user.click(screen.getByLabelText("Select every finding on this page"));
    await user.click(within(screen.getByTestId("bulk-actions")).getByRole("button", { name: "Resolve" }));
    expect(screen.getByTestId("bulk-confirm")).toHaveTextContent("Resolve 5 findings?");
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(await statuses()).toEqual(before);

    await user.click(within(screen.getByTestId("bulk-actions")).getByRole("button", { name: "Resolve" }));
    await user.click(within(screen.getByTestId("bulk-confirm")).getByRole("button", { name: "Resolve" }));
    expect(await screen.findByTestId("bulk-result")).toHaveTextContent("5 findings resolved.");
    expect(await screen.findByText("No finding needs work.")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Undo" }));
    expect(await screen.findByTestId("bulk-undone")).toHaveTextContent("5 findings are as they were.");
    // The one somebody had acknowledged is acknowledged again, and not merely open.
    await waitFor(async () => expect(await statuses()).toEqual(before));
  });

  it("shows markup in a title as text", async () => {
    await open("/security/findings");
    const table = await screen.findByTestId("security-findings");
    expect(within(table).getByText('Unexpected use of sudo: <img src=x onerror="alert(1)"> as root')).toBeInTheDocument();
    expect(table.querySelector("img, b")).toBeNull();
  });
});

describe("the timeline of a finding", () => {
  it("is asked for, says that it is correlation, and shows foreign text as text", async () => {
    const seen: URLSearchParams[] = [];
    server.use(
      http.get("*/api/v1/security/findings/:id/timeline", ({ request }) => {
        seen.push(new URL(request.url).searchParams);
        return undefined;
      }),
    );
    const { client, router, user } = await open(`/security/findings/${MOCK_FINDING_IDS.login}`);
    await screen.findByTestId("security-finding");
    expect(seen).toHaveLength(0);
    await user.click(screen.getByRole("button", { name: "Show the timeline" }));
    const list = await screen.findByTestId("finding-timeline");
    expect(Object.fromEntries(seen[0]!)).toEqual({ before: "1h", after: "1h" });
    expect(list).toHaveTextContent("nothing here says that one caused another");
    expect(list).toHaveTextContent("Not recorded here: Processes and connections");
    const events = within(list).getAllByTestId("timeline-event");
    expect(events.map((e) => e.querySelector("span")!.textContent)).toEqual(["Probing requests", "Failed SSH logins", "Finding", "Error", "Inventory change"]);
    expect(events[0]!).toHaveTextContent("Answered with success: 1");
    expect(events[1]!).toHaveTextContent("214 times");
    expect(events[3]!).toHaveTextContent('<img src=x onerror="alert(2)">');
    expect(list.querySelector("img")).toBeNull();
    expect(events[4]!).toHaveTextContent(/Between .+ and .+/);

    // Read once: a refresh or a new focus is not another look at it.
    await refreshActiveQueries(client);
    fireEvent(window, new Event("focus"));
    expect(seen).toHaveLength(1);

    await user.click(within(list).getByRole("button", { name: "Logins (1)" }));
    expect(within(list).queryByText("Failed SSH logins")).toBeNull();
    await user.selectOptions(screen.getByLabelText("Before and after"), "6h");
    await waitFor(() => expect(seen).toHaveLength(2));
    expect(await screen.findByText("1.5.0")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Open the trace" }));
    await waitFor(() => expect(router.state.location.pathname).toBe("/traces/5b8efff798038103d269b633813fc60c"));
  });

  it("says which source failed or was cut", async () => {
    server.use(
      http.get("*/api/v1/security/findings/:id/timeline", () =>
        HttpResponse.json({
          finding_id: "x", at: "2027-01-01T00:00:00Z", from: "2027-01-01T00:00:00Z", to: "2027-01-01T00:00:00Z", basis: "correlation", truncated: true, events: [],
          scope: { host_id: "h", services: [], addresses: [] },
          sources: [{ source: "requests", status: "failed", count: 0, truncated: false, message: "query timed out" }, { source: "logins", status: "ok", count: 0, truncated: true, message: "" }],
        }),
      ),
    );
    const { user } = await open(`/security/findings/${MOCK_FINDING_IDS.login}`);
    await user.click(await screen.findByRole("button", { name: "Show the timeline" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Requests could not be read, so events may be missing: query timed out");
    expect(screen.getByTestId("timeline-notes")).toHaveTextContent("because there was too much: Logins");
  });

  it("names the deployment a change happened next to, and keeps the severity", async () => {
    await open(`/security/findings/${MOCK_FINDING_IDS.sudo}`);
    const page = await screen.findByTestId("security-finding");
    expect(within(page).getByText("During a deployment")).toBeInTheDocument();
    expect(within(page).getByText("Medium")).toBeInTheDocument();
    expect(screen.getByTestId("finding-deployments")).toHaveTextContent("checkout 1.4.0 → 1.5.0");
  });
});

describe("one finding", () => {
  it("shows markup literally and links only http(s) references", async () => {
    await open(`/security/findings/${MOCK_FINDING_IDS.hostile}`);
    const page = await screen.findByTestId("security-finding");
    expect(within(page).getByRole("heading", { level: 2, name: 'Unexpected use of sudo: <img src=x onerror="alert(1)"> as root' })).toBeInTheDocument();
    expect(screen.getByTestId("evidence")).toHaveTextContent('<script>alert("evidence")</script> : TTY=pts/0');
    expect(screen.getByTestId("evidence")).toHaveTextContent("user=<i>bob</i>");
    expect(within(page).getByText("**Not bold** [not a link](https://example.com)")).toBeInTheDocument();
    expect(page.querySelector("img, script, i, b, strong")).toBeNull();

    const links = [...page.querySelectorAll("a")];
    expect(links.map((a) => a.getAttribute("href"))).toEqual(["https://example.com/advisory"]);
    expect(links[0]).toHaveAttribute("rel", "noopener noreferrer");
    expect(links[0]).toHaveAttribute("target", "_blank");
    expect(within(page).getByText("javascript:alert(document.cookie)").closest("a")).toBeNull();
    // Nobody checked the host's identity, which is not the same as a failed check.
    expect(within(page).getByText("Not checked")).toBeInTheDocument();
  });

  it("is read once, because every read is an audit event", async () => {
    const { client, user } = await open("/security/findings");
    const title = await screen.findByRole("link", { name: /^SSH password login after repeated failures/ });
    await user.hover(title);
    await new Promise((r) => setTimeout(r, 100));
    expect(mockFindingViews()).toEqual([]);

    await user.click(title);
    await screen.findByTestId("security-finding");
    await refreshActiveQueries(client);
    fireEvent(window, new Event("focus"));
    fireEvent(document, new Event("visibilitychange"));
    fireEvent(window, new Event("online"));

    // A note and an assignment answer with the finding, so it is not read again for them.
    await user.type(screen.getByLabelText("Note"), "called the owner");
    await user.click(screen.getByRole("button", { name: "Add note" }));
    expect(await screen.findByText("called the owner")).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText("Assignee"), "");
    await waitFor(() => expect(screen.getByLabelText("Assignee")).toHaveValue(""));
    expect(mockFindingViews()).toEqual([MOCK_FINDING_IDS.login]);
  });

  it("accepts a risk for at most 90 days, with a reason and an owner", async () => {
    const { user } = await open(`/security/findings/${MOCK_FINDING_IDS.sudo}`);
    await user.click(await screen.findByRole("button", { name: "Accept the risk" }));
    const form = screen.getByTestId("accept-risk-form");
    const submit = within(form).getByRole("button", { name: "Accept the risk" });
    await user.click(submit);
    // To the first field that is wrong, and not left on the button.
    expect(within(form).getByLabelText("Reason")).toHaveFocus();
    expect(within(form).getAllByText("Required.")).toHaveLength(3);

    await user.type(within(form).getByLabelText("Reason"), "Migration is running");
    await user.selectOptions(within(form).getByLabelText("Owner"), "Grace Hopper (grace@example.com)");
    const date = within(form).getByLabelText("Expires");
    expect(date).toHaveAttribute("max", dateInDays(90, Date.now()));
    fireEvent.change(date, { target: { value: dateInDays(91, Date.now()) } });
    expect(within(form).getByText("At most 90 days from today.")).toBeInTheDocument();
    await user.click(submit);
    expect(screen.getByTestId("accept-risk-form")).toBeInTheDocument();

    await user.click(within(form).getByRole("button", { name: "90 days" }));
    await user.click(submit);
    await waitFor(() => expect(screen.queryByTestId("accept-risk-form")).toBeNull());
    expect((await screen.findAllByText("Migration is running")).length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: "Revoke" })).toBeInTheDocument();
  });
});

describe("exceptions, rules and settings", () => {
  it("revokes an exception only after a confirmation", async () => {
    const { user } = await open("/security/exceptions");
    expect(await screen.findAllByTestId("exception-row")).toHaveLength(1);
    await user.click(screen.getByRole("button", { name: "Revoke" }));
    expect(screen.getAllByTestId("exception-row")).toHaveLength(1);
    await user.click(screen.getByRole("button", { name: "Revoke and reopen the finding" }));
    expect(await screen.findByText("No accepted risk is active.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Ended" }));
    expect(await screen.findAllByTestId("exception-row")).toHaveLength(2);
  });

  it("shows the server's reason for refusing a rule word for word", async () => {
    const reason = 'detection.selection: <b>"x|foo"</b> is not supported';
    // A server from before the form: the plain editor is still there.
    server.use(http.post("*/api/v1/security/rules/form", () => HttpResponse.json({ error: { code: "not_found", message: "not found" } }, { status: 405 })));
    const { user } = await open("/security/rules");
    await user.click(await screen.findByRole("button", { name: "New rule" }));
    server.use(http.post("*/api/v1/security/rules", () => HttpResponse.json({ error: { code: "invalid_argument", message: reason } }, { status: 400 }), { once: true }));
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toBe(reason);
    expect(alert.querySelector("b")).toBeNull();
    // Built-in rules can be switched but not edited, and the late scan is marked.
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    const builtin = screen.getByText("openlog.sudo-new-user").closest("tr")!;
    expect(within(builtin).queryByRole("button", { name: "Edit" })).toBeNull();
    await user.click(within(builtin).getByRole("switch"));
    await waitFor(() => expect(within(screen.getByText("openlog.sudo-new-user").closest("tr")!).getByRole("switch")).not.toBeChecked());
    expect(within(await screen.findByTestId("security-scans")).getByText("Overdue")).toBeInTheDocument();
  });

  it("saves the settings and warns while no channel is chosen", async () => {
    const { user } = await open("/security/settings");
    const form = await screen.findByTestId("security-settings");
    expect(within(form).getByText(/nothing is sent/)).toBeInTheDocument();
    expect(within(form).queryByText(/not saved/)).toBeNull();
    await user.click(within(form).getByRole("checkbox", { name: /#ops-alerts/ }));
    expect(within(form).queryByText(/nothing is sent/)).toBeNull();
    expect(within(form).getByText("You have changes that are not saved.")).toBeInTheDocument();
    await user.clear(within(form).getByLabelText("High (days)"));
    await user.type(within(form).getByLabelText("High (days)"), "5");
    await user.selectOptions(within(form).getByLabelText("Hour"), "09:00");
    await user.click(within(form).getByRole("button", { name: "Save settings" }));
    expect(await within(form).findByText("Saved.")).toBeInTheDocument();
    expect(within(form).queryByText(/not saved/)).toBeNull();
    expect(mockSecuritySettings()).toMatchObject({ fix_days: { critical: 1, high: 5, medium: 30, low: 90 }, digest_hour: 9 });
    expect(mockSecuritySettings().channel_ids).toHaveLength(1);
  });
});

describe("roles", () => {
  it("is hidden from a member, and a direct address says who may open it", async () => {
    const seen = recordLists();
    setMockRole("member");
    await open("/security/findings");
    expect(await screen.findByText("This area needs the admin role.")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Vulnerabilities" })).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Security" })).toBeNull();
    expect(screen.queryByRole("link", { name: "Findings" })).toBeNull();
    expect(seen).toEqual([]);
  });

  it("is in the navigation of an admin", async () => {
    setMockRole("admin");
    await open("/security/findings");
    expect(await screen.findByRole("navigation", { name: "Main navigation" })).toBeInTheDocument();
    expect((await screen.findAllByRole("link", { name: "Findings" })).some((l) => l.getAttribute("aria-current") === "page")).toBe(true);
    expect(await screen.findByTestId("security-findings")).toBeInTheDocument();
  });
});

describe("compliance", () => {
  it("says what is watched, what is open and what nobody watches, and claims no certification", async () => {
    await open("/security/compliance");
    const cis = await screen.findByTestId("compliance-cis-v8");
    expect(within(within(cis).getByTestId("control-1.1")).getByText("Watched, nothing open")).toBeTruthy();
    expect(within(within(cis).getByTestId("control-7.5")).getAllByRole("link", { name: "3 open" })[0]).toHaveAttribute("href", "/vulnerabilities");
    expect(within(cis).getByTestId("control-7.5").textContent).toContain("last result is too old");
    expect(within(within(cis).getByTestId("control-16.12")).getByText("Not monitored")).toBeTruthy();
    expect(screen.getByText(/3 of 153 controls/)).toBeTruthy();
    expect(screen.getByText(/no certification/)).toBeTruthy();
    expect(screen.getByText("1 open finding belongs to none of these controls.")).toBeTruthy();
  });
});
