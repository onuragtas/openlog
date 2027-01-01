// Custom checks through the real routes: what a check found is text, a check that does not run is never shown as clean, and a test
// shows rows before anything is saved.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import type { SecurityCheckDefinition } from "@/api/security";
import { checkId, decoyTablesText, parseDecoyTables } from "@/lib/security-checks";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { resetMockChecks } from "@/mocks/security-checks";
import { server } from "@/mocks/server";
import { routeTree } from "@/router";

async function open() {
  await login(MOCK_EMAIL, MOCK_PASSWORD);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({ routeTree, context: { queryClient: client }, history: createMemoryHistory({ initialEntries: ["/security/checks"] }) });
  render(
    <ThemeProvider>
      <QueryClientProvider client={client}>
        <RouterProvider router={router as never} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
  await screen.findByTestId("security-checks");
  return userEvent.setup();
}

const row = (name: string) => screen.getByText(name).closest<HTMLElement>("[data-testid=security-check-row]")!;

function record<T>(method: "put" | "post", path = ""): T[] {
  const seen: T[] = [];
  server.use(
    http[method](`*/api/v1/security/checks${path}`, async ({ request }) => {
      seen.push((await request.clone().json()) as T);
      return undefined;
    }),
  );
  return seen;
}

beforeEach(() => {
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => undefined, removeEventListener: () => undefined, addListener: () => undefined, removeListener: () => undefined }));
  vi.stubGlobal("scrollTo", () => undefined);
});
afterEach(() => {
  resetMockChecks();
  vi.unstubAllGlobals();
});

describe("custom checks", () => {
  it("shows what was found as text, and why a check does not run", async () => {
    const user = await open();
    expect(within(row("New administrator")).getByText("Does not run")).toBeInTheDocument();
    expect(row("New administrator")).toHaveTextContent("The database account may not read one of these tables or columns. sqlstate_42501");
    await user.click(screen.getByText("Balance does not match its transactions"));
    const detail = await screen.findByTestId("check-detail");
    expect(within(detail).getByText("<b>18</b>")).toBeInTheDocument();
    expect(within(detail).getAllByTestId("check-run")).toHaveLength(2);
    await user.click(screen.getByText("Shop database"));
    expect(await screen.findByText(/writes to this table are not audited/)).toBeInTheDocument();
  });

  it("starts from a template, tests it and creates it", async () => {
    const created = record<{ id: string; definition: SecurityCheckDefinition }>("post");
    const user = await open();
    await user.click(screen.getByRole("button", { name: "New query" }));
    const form = screen.getByTestId("check-form");
    await within(form).findByRole("option", { name: "Burst of sign-ups" });
    await user.selectOptions(within(form).getByLabelText("Start from a template"), "Burst of sign-ups");
    expect(within(form).getByLabelText("Query")).toHaveValue("SELECT count(*) AS sign_ups FROM app_user WHERE created_at > now() - interval '1 hour'");
    // A database that does not allow queries from here can be seen and not chosen.
    expect(await within(form).findByRole("option", { name: /db-1 · ledger/ })).toBeDisabled();
    expect(within(form).getByRole("button", { name: "Test now" })).toBeDisabled();
    await user.selectOptions(within(form).getByLabelText("Database"), "db-1 · blog");
    expect(within(form).getByLabelText("Query")).toHaveValue("SELECT count(*) AS sign_ups FROM app_user WHERE created_at > now() - interval 1 hour");
    await user.click(within(form).getByRole("button", { name: "Test now" }));
    expect(await within(form).findByTestId("check-result", {}, { timeout: 4000 })).toHaveTextContent("212");
    expect(created).toHaveLength(0);
    await user.click(within(form).getByRole("button", { name: "Create" }));
    await waitFor(() => expect(created).toHaveLength(1));
    expect(created[0]).toMatchObject({ id: "burst-of-sign-ups", definition: { severity: "medium", query: { kind: "number", database: "blog", operator: ">", threshold: 200, columns: [{ name: "sign_ups" }], interval_seconds: 600 } } });
    expect(created[0]!.definition.query).not.toHaveProperty("allowed_rows");
    await waitFor(() => expect(row("Burst of sign-ups")).toHaveTextContent("No result yet"));
  });

  it("writes a watch with one name per line", async () => {
    const saved = record<{ version: number; definition: SecurityCheckDefinition }>("put", "/shop-database");
    const user = await open();
    await user.click(within(row("Shop database")).getByRole("button", { name: "Edit" }));
    const form = screen.getByTestId("check-form");
    expect(within(form).getByLabelText("Decoy tables")).toHaveValue("public.bank_accounts_old backup@local");
    await user.type(within(form).getByLabelText("Who may write"), "\nshop_worker@10.0.0.0/24\n");
    await user.click(within(form).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(saved).toHaveLength(1));
    expect(saved[0]).toMatchObject({ version: 1, definition: { watch: { writers: ["shop_app@10.0.0.11", "shop_worker@10.0.0.0/24"], decoy_tables: [{ name: "public.bank_accounts_old", readers: ["backup@local"] }] } } });
  });

  it("restores an old version", async () => {
    const user = await open();
    await user.click(screen.getByText("Balance does not match its transactions"));
    await user.click(await screen.findByRole("button", { name: "Restore" }));
    await user.click(screen.getByRole("button", { name: "Make this the newest version" }));
    expect(await screen.findByText(/restored from version 1/)).toBeInTheDocument();
  });

  it("lets a check that is defined on its host be switched off and not edited", async () => {
    const user = await open();
    const host = row("Refunds nobody approved");
    expect(within(host).queryByRole("button", { name: "Edit" })).toBeNull();
    await user.click(within(host).getByRole("switch"));
    await waitFor(() => expect(row("Refunds nobody approved")).toHaveTextContent("Off"));
  });

  it("offers no editing to who may not, and no switch back on", async () => {
    server.use(http.get("*/api/v1/security/checks", async () => HttpResponse.json({ checks: [], can_manage: false })));
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const router = createRouter({ routeTree, context: { queryClient: client }, history: createMemoryHistory({ initialEntries: ["/security/checks"] }) });
    render(
      <ThemeProvider>
        <QueryClientProvider client={client}>
          <RouterProvider router={router as never} />
        </QueryClientProvider>
      </ThemeProvider>,
    );
    expect(await screen.findByText("There is no custom check yet.")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "New query" })).toBeNull();
  });
});

describe("names and lists", () => {
  it("makes an id of a name", () => {
    expect(checkId("Ödeme: onaysız, çıkış!")).toBe("odeme-onaysiz-cikis");
    expect(checkId("İade")).toBe("iade");
    expect(checkId("  ")).toBe("");
  });
  it("reads decoy tables and writes them back", () => {
    const text = "public.old backup@local mon@192.0.2.4\nother";
    expect(parseDecoyTables(`${text}\n\n`)).toEqual([{ name: "public.old", readers: ["backup@local", "mon@192.0.2.4"] }, { name: "other", readers: [] }]);
    expect(decoyTablesText(parseDecoyTables(text))).toBe(text);
  });
});
