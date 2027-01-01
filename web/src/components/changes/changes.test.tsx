import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";
import { login } from "@/api/account";
import { changeType, emptyDraft, draftToInput, validateDraft } from "@/lib/alerts";
import { fieldChanges } from "@/lib/changes";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { HOST_IDS } from "@/mocks/fixtures";
import { server } from "@/mocks/server";
import { HostChanges } from "./HostChanges";

async function renderTab() {
  await login(MOCK_EMAIL, MOCK_PASSWORD);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <HostChanges hostId={HOST_IDS.web} />
    </QueryClientProvider>,
  );
  return screen.findByTestId("host-changes");
}

describe("the Changes tab", () => {
  it("shows the last seven days with what an upgrade folded and the deployment near a change", async () => {
    const table = await renderTab();
    const rows = within(table).getAllByTestId("change-row");
    expect(rows).toHaveLength(3); // the user added 20 days ago is not in the range
    expect(within(table).getByText("tcp:0.0.0.0:4444")).toBeInTheDocument();
    expect(within(table).getByText(/1 more part of this upgrade/)).toBeInTheDocument();
    expect(within(table).getByTestId("change-deployment")).toHaveTextContent("checkout 1.4.0 → 1.5.0");
    expect(within(table).getByText(/shop:1\.4\.0 → shop:1\.5\.0/)).toBeInTheDocument();
  });

  it("filters, sorts and starts over on the server", async () => {
    const seen: URLSearchParams[] = [];
    server.events.on("request:start", ({ request }) => {
      if (request.url.includes("/changes")) seen.push(new URL(request.url).searchParams);
    });
    const user = userEvent.setup();
    await renderTab();
    const last = () => seen[seen.length - 1]!;
    expect(last().get("sort")).toBe("time");
    expect(last().get("dir")).toBe("desc");
    await user.selectOptions(screen.getByLabelText("Range"), "30");
    await waitFor(() => expect(screen.getAllByTestId("change-row")).toHaveLength(4));
    await user.selectOptions(screen.getByLabelText("Category"), "package");
    await waitFor(() => expect(screen.getAllByTestId("change-row")).toHaveLength(1));
    expect(last().get("category")).toBe("package");
    await user.click(screen.getByRole("checkbox", { name: "Hide package changes" }));
    expect(await screen.findByText("No changes in this range.")).toBeInTheDocument();
    expect(last().get("explained")).toBe("false");
  });

  it("puts what a deployment usually explains last, and still shows it", async () => {
    const user = userEvent.setup();
    const table = await renderTab();
    await user.click(screen.getByRole("checkbox", { name: "Unusual first" }));
    await waitFor(() => expect(within(table).getAllByTestId("change-row")[0]!).toHaveTextContent("tcp:0.0.0.0:4444"));
    const rows = within(table).getAllByTestId("change-row");
    expect(rows).toHaveLength(3);
    expect(within(rows[2]!).queryByText("During a deployment") ?? within(rows[1]!).getByText("During a deployment")).toBeInTheDocument();
    expect(within(rows[0]!).queryByText("During a deployment")).toBeNull();
  });

  it("renders what a host sent as text", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    server.use(
      http.get("*/api/v1/hosts/:hostId/changes", () =>
        HttpResponse.json({
          host_id: "h", has_more: false,
          changes: [{ time: "2026-12-31T10:00:00Z", previous_time: "2026-12-31T09:00:00Z", category: "user", key: "<img src=x onerror=alert(1)>", kind: "added", old: null, new: { shell: "<b>sh</b>" }, explained_by: "", related: [], deployments: [] }],
        }),
      ),
    );
    const table = await renderTab();
    expect(within(table).getByText("<img src=x onerror=alert(1)>")).toBeInTheDocument();
    expect(table.querySelector("img, b")).toBeNull();
  });
});

describe("fieldChanges", () => {
  it("names the fields that differ, and all of an item that is new", () => {
    expect(fieldChanges({ a: 1, b: [1], c: "x" }, { a: 1, b: [1, 2], d: "y" })).toEqual([
      { field: "b", from: "1", to: "1, 2" },
      { field: "c", from: "x", to: "–" },
      { field: "d", from: "–", to: "y" },
    ]);
    expect(fieldChanges(null, { port: 22, owner: "" })).toEqual([{ field: "port", to: "22" }]);
  });
});

describe("inventory change rules", () => {
  it("sends the condition the server knows and asks for at least one kind", () => {
    const d = { ...changeType(emptyDraft("log_match"), "inventory_change"), name: "New port", key_pattern: " tcp:* " };
    expect(draftToInput(d)).toMatchObject({
      type: "inventory_change", for_seconds: 0,
      condition: { category: "listening_port", key_pattern: "tcp:*", kinds: ["added"], unexplained_only: false, filters: [], window_seconds: 900 },
    });
    expect(validateDraft(d)).toEqual({});
    expect(validateDraft({ ...d, kinds: [] }).kinds).toEqual({ key: "required" });
  });
});
