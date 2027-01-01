// Reviews with AI through the real routes: nothing is switched on without agreeing to what is sent, the key never comes back, and what a model
// wrote stays text.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import type { SecurityReviewNoteInput, SecurityReviewSettingsInput } from "@/api/security-review";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { MOCK_FINDING_IDS, mockFindingViews, resetMockSecurity } from "@/mocks/security";
import { askMockQuestions, enableMockReviews, mockSentReads, resetMockReviews, setMockReviewer } from "@/mocks/security-review";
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
  return { client, user: userEvent.setup() };
}

function record<T>(method: "put" | "post", path: string): T[] {
  const seen: T[] = [];
  server.use(
    http[method](`*/api/v1/security/${path}`, async ({ request }) => {
      seen.push((await request.clone().json()) as T);
      return undefined;
    }),
  );
  return seen;
}

const FINDING = `/security/findings/${MOCK_FINDING_IDS.login}`;

beforeEach(() => {
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => undefined, removeEventListener: () => undefined, addListener: () => undefined, removeListener: () => undefined }));
  vi.stubGlobal("scrollTo", () => undefined);
});
afterEach(() => {
  resetMockSecurity();
  resetMockReviews();
  vi.unstubAllGlobals();
});

describe("review settings", () => {
  it("says what is sent and needs a key and agreement before it is switched on", async () => {
    const sent = record<SecurityReviewSettingsInput>("put", "review-settings");
    const { client, user } = await open("/security/settings");
    const form = await screen.findByTestId("review-settings", {}, { timeout: 10_000 });
    const save = within(form).getByRole("button", { name: "Save review settings" });
    expect(within(form).getByRole("button", { name: "Test the connection" })).toBeDisabled();
    await user.click(within(form).getByLabelText("Allow reviews with AI"));
    await user.click(within(form).getByLabelText("Answer questions from Telegram"));
    expect(screen.getByTestId("review-consent")).toHaveTextContent("When questions from Telegram are switched on");
    expect(screen.getByTestId("review-consent")).toHaveTextContent("log lines, command lines, user names, addresses");
    // Each time it cannot be saved it says why.
    expect(screen.getByTestId("review-blocked")).toHaveTextContent("enter the API key of an Anthropic account");
    await user.type(within(form).getByLabelText("Anthropic API key"), "sk-ant-api03-0123456789abcdef");
    expect(save).toBeDisabled();
    expect(save).toHaveAccessibleDescription(/tick the box/);
    await user.click(within(form).getByLabelText(/I understand this/));
    expect(screen.queryByTestId("review-blocked")).toBeNull();
    await user.click(save);
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0]).toEqual({ enabled: true, automatic: false, model: "claude-opus-5-6", language: "en", daily_limit: 20, questions: true, provider: "api", api_key: "sk-ant-api03-0123456789abcdef", consent_version: 2 });
    const stored = await screen.findByTestId("review-key-stored");
    expect(stored).toHaveTextContent(`Entered by ${MOCK_EMAIL}`);
    expect(screen.queryByTestId("review-consent")).toBeNull();
    expect(screen.getByLabelText("Anthropic API key")).toHaveValue("");
    await waitFor(() => expect(JSON.stringify(client.getMutationCache().getAll().map((m) => m.state.variables))).not.toContain("sk-ant"));

    await user.click(screen.getByRole("button", { name: "Test the connection" }));
    expect(await screen.findByTestId("review-test")).toHaveTextContent("claude-opus-5-6 answered in 1.2 seconds");

    // A change without the key keeps it.
    await user.click(screen.getByLabelText("Review critical and high events by themselves"));
    await user.click(screen.getByRole("button", { name: "Save review settings" }));
    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]).not.toHaveProperty("api_key");
    expect(sent[1]).toMatchObject({ automatic: true, enabled: true });
  });

  it("explains a failed test and shows words of a newer server as they are", async () => {
    enableMockReviews();
    server.use(http.post("*/api/v1/security/review-settings/test", () => HttpResponse.json({ ok: false, model: "m", milliseconds: 0, error_code: "auth", error: "invalid x-api-key" })));
    const { user } = await open("/security/settings");
    await user.click(await screen.findByRole("button", { name: "Test the connection" }, { timeout: 10_000 }));
    expect(await screen.findByTestId("review-test")).toHaveTextContent("Anthropic does not accept the API key. Enter a valid one in Security > Settings. invalid x-api-key");
  });

  it("lets a person choose the reviewer of the installation, with a text of its own and no key", async () => {
    setMockReviewer("idle");
    const sent = record<SecurityReviewSettingsInput>("put", "review-settings");
    const { user } = await open("/security/settings");
    const form = await screen.findByTestId("review-settings", {}, { timeout: 10_000 });
    await user.click(within(form).getByLabelText("Allow reviews with AI"));
    await user.click(within(form).getByLabelText(/I understand this/));
    await user.click(within(form).getByLabelText(/A reviewer on your own machine/));
    // What was agreed to was the other text, and there is no place for a key or a credential.
    expect(within(form).getByLabelText(/I understand this/)).not.toBeChecked();
    expect(screen.queryByLabelText("Anthropic API key")).toBeNull();
    expect(form.querySelector("input[type=password]")).toBeNull();
    expect(screen.getByTestId("review-consent")).toHaveTextContent("It is for your own use, and you have to follow the terms of the tool's provider.");
    expect(within(form).getByRole("link", { name: /terms of Claude Code/ })).toHaveAttribute("href", "https://code.claude.com/docs/en/legal-and-compliance");
    expect(within(form).getByText(/It does nothing until you save this choice/)).toBeInTheDocument();
    await user.click(within(form).getByLabelText(/I understand this/));
    await user.click(within(form).getByRole("button", { name: "Save review settings" }));
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(sent[0]).toEqual({ enabled: true, automatic: false, model: "claude-opus-5-6", language: "en", daily_limit: 20, questions: false, provider: "own", consent_version: 1 });
    expect(await screen.findByText(/Agreed by/)).toBeInTheDocument();
  });

  it("says what is missing at the reviewer, with the command, and tests it", async () => {
    enableMockReviews({ provider: "own" });
    setMockReviewer("signed_out", {}, { consent_version: 1 });
    const { user } = await open("/security/settings");
    const own = await screen.findByTestId("own-reviewer", {}, { timeout: 10_000 });
    expect(own).toHaveTextContent("Nobody is signed in");
    expect(own).toHaveTextContent("2.1.352");
    expect(screen.getByTestId("reviewer-sign-in")).toHaveTextContent("sudo docker exec -it 4c910fa7e020 openlog-reviewer sign-in");
    setMockReviewer("ready", {}, { consent_version: 1 }); // the page sees it by itself
    await waitFor(() => expect(screen.getByTestId("own-reviewer")).toHaveTextContent("Signed inyes"), { timeout: 10_000 });
    expect(screen.queryByTestId("reviewer-sign-in")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Test the reviewer" }));
    expect(await screen.findByTestId("reviewer-test")).toHaveTextContent("claude-opus-5-6 answered in 2.4 seconds");
  }, 30_000);

  it("says how to get a reviewer", async () => {
    setMockReviewer("idle", {}, { set_up: false, available: false, reviewers: [] });
    const { user } = await open("/security/settings");
    await user.click(await screen.findByLabelText(/A reviewer on your own machine/, {}, { timeout: 10_000 }));
    expect(screen.getByTestId("own-reviewer")).toHaveTextContent("install-server.sh | sudo sh");
    await user.click(screen.getByLabelText("Allow reviews with AI"));
    await user.click(screen.getByLabelText(/I understand this/));
    expect(screen.getByRole("button", { name: "Save review settings" })).toBeDisabled();
    expect(screen.getByTestId("review-blocked")).toHaveTextContent("run the command above on the server first");
  });

  it("names the operator where there are several organizations", async () => {
    setMockReviewer("idle", {}, { available: false, reviewers: [] });
    const { user } = await open("/security/settings");
    await user.click(await screen.findByLabelText(/A reviewer on your own machine/, {}, { timeout: 10_000 }));
    expect(screen.getByTestId("own-reviewer")).toHaveTextContent("the operator allows it for each organization");
  });

  it("is as before on an older server", async () => {
    enableMockReviews({ provider: undefined, own: undefined });
    await open("/security/settings");
    await screen.findByTestId("review-settings", {}, { timeout: 10_000 });
    expect(screen.queryByTestId("review-provider")).toBeNull();
    expect(screen.getByLabelText("Anthropic API key")).toBeInTheDocument();
  });

  it("keeps notes that a person writes", async () => {
    const sent = record<SecurityReviewNoteInput>("post", "review-notes");
    const { user } = await open("/security/settings");
    await user.click(await screen.findByRole("button", { name: "Add a note" }, { timeout: 10_000 }));
    await user.type(screen.getByLabelText("Fact"), "192.0.2.0/28 is our pentest company.");
    await user.selectOptions(screen.getByLabelText("About"), "An address");
    await user.type(screen.getByLabelText("Address or network"), "192.0.2.0/28");
    await user.click(screen.getByRole("button", { name: "Save note" }));
    expect(await within(screen.getByTestId("review-notes")).findByText("An address: 192.0.2.0/28")).toBeInTheDocument();
    expect(sent).toEqual([{ scope: "address", scope_value: "192.0.2.0/28", text: "192.0.2.0/28 is our pentest company.", suggested: false }]);
  });
});

describe("questions from Telegram", () => {
  it("are listed with their answers as text, and what was sent is read on request", async () => {
    enableMockReviews({ questions: true });
    askMockQuestions(27);
    const { user } = await open("/security/settings");
    const list = await screen.findByTestId("questions", {}, { timeout: 10_000 });
    expect(within(list).getAllByTestId("question")).toHaveLength(25);
    const [first, second] = within(list).getAllByTestId("question");
    expect(first!).toHaveTextContent("<b>412</b> attempts");
    expect(first!).toHaveTextContent("tries to instruct the AI");
    expect(second!).toHaveTextContent("There was no answer. It needed more than one review or question may use.");
    expect(mockSentReads()).toBe(0);
    await user.click(within(first!).getByRole("button", { name: /Show what it rests on/ }));
    expect(await within(first!).findByText(/<i>deploy<\/i>/)).toBeInTheDocument();
    expect(first!).toHaveTextContent("1. Logins");
    expect(mockSentReads()).toBe(1);
    await user.click(screen.getByRole("button", { name: "Next" }));
    await waitFor(() => expect(within(list).getAllByTestId("question")).toHaveLength(2));
  });

  it("take no room where nobody asks", async () => {
    await open("/security/settings");
    await screen.findByTestId("review-settings", {}, { timeout: 10_000 });
    await waitFor(() => expect(screen.queryByText("Questions from Telegram")).toBeNull());
  });
});

describe("review of a finding", () => {
  it("says that reviews are off", async () => {
    await open(FINDING);
    expect(await screen.findByText(/Reviews with AI are switched off/, {}, { timeout: 10_000 })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Review with AI" })).toBeNull();
  });

  it("is not there on an older server", async () => {
    server.use(http.get("*/api/v1/security/findings/:id/reviews", () => new HttpResponse(null, { status: 404 })));
    await open(FINDING);
    await screen.findByTestId("security-finding", {}, { timeout: 10_000 });
    await waitFor(() => expect(screen.queryByText("Review with AI")).toBeNull());
  });

  it("asks, waits, and shows the verdict with what supports it", async () => {
    enableMockReviews();
    const notes = record<SecurityReviewNoteInput>("post", "review-notes");
    const { user } = await open(FINDING);
    await user.click(await screen.findByRole("button", { name: "Review with AI" }, { timeout: 10_000 }));
    expect(await screen.findByText("Waiting to start…")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Review again" })).toBeDisabled();
    const review = screen.getByTestId("review");
    expect(await within(review).findByText("Suspicious", {}, { timeout: 15_000 })).toBeInTheDocument();
    expect(review).toHaveTextContent("Confidence 47% · 2 checks made");
    expect(review).toHaveTextContent("<img src=x onerror=alert(1)>");
    expect(review.querySelector("img")).toBeNull();
    expect(review).toHaveTextContent("(check 1, 2)");
    expect(within(review).getByText("no check behind this")).toBeInTheDocument();
    expect(screen.getByTestId("review-warnings")).toHaveTextContent("Some reasons name no check that was made.");
    expect(screen.getByTestId("review-warnings")).toHaveTextContent("a_warning_of_tomorrow");
    expect(review).toHaveTextContent("41,250 tokens read (30,000 from the cache), 2,100 written");
    // The finding was read once: each read is an audit event.
    expect(mockFindingViews()).toHaveLength(1);

    expect(mockSentReads()).toBe(0);
    await user.click(within(review).getByRole("button", { name: "Show what was sent" }));
    const sent = await screen.findByTestId("review-sent");
    expect(sent).toHaveTextContent("DB_PASSWORD=*** <b>x</b>");
    expect(mockSentReads()).toBe(1);

    await user.click(within(review).getByRole("button", { name: "Add this note" }));
    await user.click(within(review).getByRole("button", { name: "Save note" }));
    await waitFor(() => expect(notes).toEqual([{ scope: "address", scope_value: "198.51.100.7", text: "198.51.100.7 is the office.", suggested: true }]));
    await waitFor(() => expect(screen.queryByTestId("review-suggested")).toBeNull());
  }, 30_000);

  it("says at once that no reviewer is there", async () => {
    enableMockReviews({ provider: "own" });
    await open(FINDING);
    expect(await screen.findByTestId("review-problem", {}, { timeout: 10_000 })).toHaveTextContent("A review cannot be asked for now. No reviewer is connected.");
    expect(screen.getByRole("button", { name: "Review with AI" })).toBeDisabled();
  });

  it("stops at the limit", async () => {
    enableMockReviews({ used_today: 20 });
    await open(FINDING);
    expect(await screen.findByRole("button", { name: "Review with AI" }, { timeout: 10_000 })).toBeDisabled();
    expect(screen.getByText("The limit of 20 reviews in 24 hours is reached.")).toBeInTheDocument();
  });
});
