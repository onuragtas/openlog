import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { beforeEach, describe, expect, it } from "vitest";
import { login } from "@/api/account";
import type { InstallationPatch } from "@/api/installation";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { resetMockInstallation } from "@/mocks/installation";
import { server } from "@/mocks/server";
import { ServerSettings } from "./ServerSettings";

async function renderPage() {
  await login(MOCK_EMAIL, MOCK_PASSWORD);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({ routeTree: createRootRoute({ component: ServerSettings }), history: createMemoryHistory({ initialEntries: ["/"] }) });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  await screen.findByRole("heading", { name: "Heartbeat" });
}

const section = (name: string) => within(screen.getByRole("heading", { name }).closest("section")!);

describe("ServerSettings", () => {
  beforeEach(() => resetMockInstallation());

  it("stores the heartbeat address without showing it again, and tests it", async () => {
    const user = userEvent.setup();
    await renderPage();
    const hb = section("Heartbeat");
    expect(hb.queryByRole("button", { name: "Test now" })).not.toBeInTheDocument();
    const input = hb.getByLabelText("Address");
    await user.type(input, "https://hc.example.com/secret-id");
    await user.click(hb.getByRole("button", { name: "Save" }));
    expect(await hb.findByText("hc.example.com")).toBeInTheDocument();
    expect(input).toHaveValue("");
    await user.click(hb.getByRole("button", { name: "Test now" }));
    expect(await hb.findByText("The service answered.")).toBeInTheDocument();
  });

  it("asks for the secret key again when the bucket address changes", async () => {
    const user = userEvent.setup();
    const sent: InstallationPatch[] = [];
    server.events.on("request:start", ({ request }) => {
      if (request.method === "PATCH") void request.clone().json().then((b) => sent.push(b as InstallationPatch));
    });
    await renderPage();
    const b = section("Backups");
    await user.click(b.getByLabelText("Copy each backup to S3-compatible storage"));
    await user.type(b.getByLabelText("Bucket address"), "https://s3.example.com/b/");
    await user.type(b.getByLabelText("Access key"), "AK");
    expect(b.getByLabelText("Secret key")).toBeRequired();
    await user.type(b.getByLabelText("Secret key"), "s3cret");
    await user.click(b.getByRole("button", { name: "Save" }));
    expect(await b.findByText("A secret key is stored. Leave empty to keep it.")).toBeInTheDocument();
    expect(b.getByLabelText("Secret key")).toHaveValue("");
    expect(sent[0]?.backup?.s3).toMatchObject({ url: "https://s3.example.com/b/", secret_access_key: "s3cret" });
    await user.type(b.getByLabelText("Bucket address"), "other/");
    expect(b.getByLabelText("Secret key")).toBeRequired();
    server.events.removeAllListeners();
  });

  it("shows what the environment fixes and does not send it", async () => {
    const user = userEvent.setup();
    let body: InstallationPatch = {};
    server.use(
      http.patch("*/api/v1/installation/settings", async ({ request }) => {
        body = (await request.json()) as InstallationPatch;
        return HttpResponse.json({ error: { code: "invalid_argument", message: "backup.at: must be a time" } }, { status: 400 });
      }),
    );
    resetMockInstallation({
      heartbeat: { set: true, host: "env.example.com", source: "environment", checked_at: null, last_success_at: null, problem: "storage_writes: disk full", error: "" },
      backup: {
        available: true, enabled: true, at: "02:30", keep_days: 30, s3: null,
        sources: { enabled: "default", at: "default", keep_days: "environment", s3: "default" },
        last_success_at: null, last_file: "", size_bytes: 0, error: "", copy_last_success_at: null, copy_error: "",
        warning: "Last good backup of the PostgreSQL database: never.", last_request: null,
      },
    });
    await renderPage();
    const hb = section("Heartbeat");
    expect(hb.getByText(/Set by OPENLOG_HEARTBEAT_URL on the server/)).toBeInTheDocument();
    expect(hb.queryByLabelText("Address")).not.toBeInTheDocument();
    expect(hb.getByText(/storage_writes: disk full/)).toBeInTheDocument();
    const b = section("Backups");
    expect(b.getByLabelText("Keep for (days)")).toBeDisabled();
    expect(b.getByRole("alert")).toHaveTextContent("The last good backup is too old.");
    await user.click(b.getByRole("button", { name: "Save" }));
    expect(await b.findByText("backup.at: must be a time")).toBeInTheDocument();
    expect(body.backup).toEqual({ enabled: true, at: "02:30", s3: null });
  });

  it("closes sign-up at once and asks before opening it", async () => {
    const user = userEvent.setup();
    await renderPage();
    const s = section("Sign-up");
    await user.click(s.getByRole("button", { name: "Close sign-up" }));
    expect(await s.findByText("Closed")).toBeInTheDocument();
    await user.click(s.getByRole("button", { name: "Open sign-up again" }));
    expect(s.getByText("Closed")).toBeInTheDocument();
    await user.click(s.getByRole("button", { name: "Open sign-up" }));
    expect(await s.findByText("Open to everybody")).toBeInTheDocument();
  });

  it("does not offer to open what the environment keeps closed", async () => {
    resetMockInstallation({ signup: { open: false, allowed: false } });
    await renderPage();
    const s = section("Sign-up");
    expect(s.queryByRole("button")).not.toBeInTheDocument();
    expect(s.getByText(/OPENLOG_SIGNUP_ENABLED=true/)).toBeInTheDocument();
  });

  it("chooses who is told and makes a backup on request", async () => {
    const user = userEvent.setup();
    await renderPage();
    const n = section("Who is told about problems of openlog");
    await user.click(n.getByLabelText(/Ops Slack/));
    await user.click(n.getByRole("button", { name: "Save" }));
    expect(await n.findByText(/^Saved\./)).toBeInTheDocument();
    const b = section("Backups");
    await user.click(b.getByRole("button", { name: "Back up now" }));
    expect(await b.findByText(/daily-now\.dump/)).toBeInTheDocument();
  });
});
