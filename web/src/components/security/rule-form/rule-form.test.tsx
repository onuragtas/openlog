// Writing a rule with the form, through the real routes: from a line of the log to a stored rule, and what happens when something is missing.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import type { SecurityRuleForm } from "@/api/security";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { resetMockSecurity } from "@/mocks/security";
import { server } from "@/mocks/server";
import { routeTree } from "@/router";

const LONG = { timeout: 10_000 };

async function open(url = "/security/rules") {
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

/** The sources that were stored. */
function recordSaved() {
  const saved: string[] = [];
  const keep = async ({ request }: { request: Request }) => {
    saved.push(((await request.clone().json()) as { source: string }).source);
    return undefined;
  };
  server.use(http.post("*/api/v1/security/rules", keep), http.put("*/api/v1/security/rules/:id", keep));
  return saved;
}

beforeEach(() => {
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => undefined, removeEventListener: () => undefined, addListener: () => undefined, removeListener: () => undefined }));
  vi.stubGlobal("scrollTo", () => undefined);
});
afterEach(() => {
  resetMockSecurity();
  vi.unstubAllGlobals();
});

it("goes from a line of the log to a stored rule without any YAML", async () => {
  const saved = recordSaved();
  const { user } = await open();
  await user.click(await screen.findByRole("button", { name: "New rule" }, LONG));
  await user.click(await screen.findByRole("button", { name: /From a line in the log/ }, LONG));
  await user.click((await screen.findAllByTestId("start-line", {}, LONG)).find((x) => x.textContent!.includes("payment refused"))!);

  expect(await screen.findByTestId("preview-verdict", {}, LONG)).toHaveTextContent("In the last 24 hours this would have made 3 findings from 5 log lines.");
  expect(screen.getByLabelText("Name of the program")).toHaveValue("shop");
  expect(screen.getByTestId("preview-finding")).toHaveTextContent("customer0@example.com");

  // A part of the line that is selected gets a name and can stand in the title.
  const line = screen.getByTestId<HTMLTextAreaElement>("line-marker");
  const at = line.value.indexOf("1200");
  line.setSelectionRange(at, at + 4);
  fireEvent.select(line);
  await user.type(within(screen.getByTestId("mark-form")).getByLabelText('Name for "1200"'), "Order No{Enter}");
  const title = screen.getByLabelText("Title of the finding");
  await user.clear(title);
  await user.type(title, "Refused: ");
  await user.click(screen.getAllByRole("button", { name: "Insert order_no" })[0]!);
  expect(title).toHaveValue("Refused: {order_no}");
  await waitFor(() => expect(screen.getByTestId("preview-finding")).toHaveTextContent("Refused: 1200"), LONG);

  const name = screen.getByLabelText("Name of the rule");
  await user.clear(name);
  await waitFor(() => expect(screen.getByTestId("preview-missing")).toHaveTextContent("A name for the rule"));
  expect(screen.getByRole("button", { name: "Create rule" })).toBeDisabled();
  await user.type(name, "Ödeme reddedildi");
  await waitFor(() => expect(screen.getByRole("button", { name: "Create rule" })).toBeEnabled(), LONG);
  await user.click(screen.getByRole("button", { name: "Create rule" }));
  await waitFor(() => expect(saved).toHaveLength(1), LONG);
  expect(saved[0]).toContain("id: custom.odeme-reddedildi");
  expect(saved[0]).toContain("expect: match");
  expect(saved[0]).toContain("expect: clean"); // nobody chose it
  expect(await screen.findByText("Ödeme reddedildi", {}, LONG)).toBeInTheDocument();
});

it("says why a pasted line does not match, and keeps a wrong example from being saved", async () => {
  const { user } = await open();
  await user.click(await screen.findByRole("button", { name: "New rule" }, LONG));
  await user.click(await screen.findByTestId("template-word-in-a-log", {}, LONG));
  await screen.findByTestId("preview-verdict", {}, LONG);
  fireEvent.change(screen.getByLabelText("Try a line of your own"), { target: { value: "Jan  5 10:11:12 web-1 cron[7]: payment accepted" } });
  const result = await screen.findByTestId("line-result", {}, LONG);
  expect(result).toHaveTextContent('It is from the program cron, and the rule looks at "shop".');
  expect(result).toHaveTextContent('The line contains "payment refused": not true here.');
  await user.click(within(result.parentElement!).getByRole("button", { name: "Should match" }));
  await waitFor(() => expect(screen.getByTestId("preview-missing")).toHaveTextContent("An example comes out wrong"), LONG);
  expect(screen.getByRole("button", { name: "Create rule" })).toBeDisabled();
  const wrong = screen.getAllByTestId("rule-sample").find((x) => x.textContent!.includes("comes out wrong"))!;
  await user.click(within(wrong).getByRole("button"));
  await waitFor(() => expect(screen.getByRole("button", { name: "Create rule" })).toBeEnabled(), LONG);
});

it("asks once more before it stores a rule that matched nothing", async () => {
  const saved = recordSaved();
  const { user } = await open();
  await user.click(await screen.findByRole("button", { name: "New rule" }, LONG));
  await user.click(await screen.findByRole("button", { name: /Empty rule/ }, LONG));
  await waitFor(() => expect(screen.getByTestId("preview-missing")).toHaveTextContent("A value for a condition"), LONG);
  fireEvent.change(screen.getByLabelText("Value"), { target: { value: "never seen" } });
  fireEvent.change(screen.getByLabelText("Name of the rule"), { target: { value: "Quiet" } });
  await waitFor(() => expect(screen.getByTestId("preview-verdict")).toHaveTextContent("nothing matched"), LONG);
  await waitFor(() => expect(screen.getByRole("button", { name: "Create rule" })).toBeEnabled(), LONG);
  await user.click(screen.getByRole("button", { name: "Create rule" }));
  expect(saved).toHaveLength(0);
  await user.click(screen.getByRole("button", { name: "It matched nothing. Save it anyway" }));
  await waitFor(() => expect(saved).toHaveLength(1), LONG);
});

it("keeps the YAML of a rule, with its comments, until the form is changed", async () => {
  const sent: { source?: string; form?: SecurityRuleForm }[] = [];
  server.use(http.post("*/api/v1/security/rules/preview", async ({ request }) => void sent.push((await request.clone().json()) as (typeof sent)[number])));
  const { user } = await open();
  await user.click(await screen.findByRole("button", { name: "Edit" }, LONG));
  await screen.findByTestId("preview-verdict", {}, LONG);
  expect(sent[0]!.source).toContain("for backup from");
  expect(sent[0]!.form).toBeUndefined();
  expect(screen.getByRole("button", { name: "Save rule" })).toBeDisabled();
  await user.selectOptions(screen.getByLabelText("How bad is it?"), "critical");
  await waitFor(() => expect(sent.at(-1)!.form?.severity).toBe("critical"), LONG);
  await user.click(screen.getByRole("button", { name: "Advanced: YAML" }));
  expect((await screen.findByLabelText<HTMLTextAreaElement>("The rule as YAML", {}, LONG)).value).toContain("level: critical");
  await user.click(screen.getByRole("button", { name: "Back to the form" }));
  expect(await screen.findByLabelText("How bad is it?", {}, LONG)).toHaveValue("critical");
});

it("opens what the form cannot show as YAML, with the reason", async () => {
  server.use(http.post("*/api/v1/security/rules/form", async ({ request }) => HttpResponse.json({ source: ((await request.json()) as { source: string }).source, form: null, form_reason: "nested", problems: [] })));
  const { user } = await open();
  await user.click(await screen.findByRole("button", { name: "Edit" }, LONG));
  const yaml = await screen.findByTestId("rule-yaml", {}, LONG);
  expect(yaml).toHaveTextContent("it has conditions inside conditions");
  expect(within(yaml).getByLabelText<HTMLTextAreaElement>("The rule as YAML").value).toContain("custom.backup-account-login");
});

it("copies a built-in rule under an id of its own", async () => {
  const { user } = await open();
  await user.click((await screen.findAllByRole("button", { name: "Copy as my own rule" }, LONG))[0]!);
  await user.click(await screen.findByText("More details", {}, LONG));
  expect(screen.getByLabelText<HTMLInputElement>("Id").value).toMatch(/^custom\./);
  expect(screen.getByRole("button", { name: "Create rule" })).toBeInTheDocument();
});

it("leads from the number of open findings to those findings, and back to all", async () => {
  const { router, user } = await open();
  const link = (await screen.findAllByRole("link", { name: /^Open findings of/ }, LONG))[0]!;
  await user.click(link);
  const chip = await screen.findByTestId("rule-filter", {}, LONG);
  expect(router.state.location.search).toHaveProperty("rule_id");
  await user.click(within(chip).getByRole("button"));
  await waitFor(() => expect(router.state.location.search).not.toHaveProperty("rule_id"));
});
