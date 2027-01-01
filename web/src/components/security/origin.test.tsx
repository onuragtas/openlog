// DMARC reports and the origin of programs through the real routes (D-176). Reports, paths and names of services may be an attacker's own words.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { login } from "@/api/account";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { HOST_IDS } from "@/mocks/fixtures";
import { mockOrigin, resetMockOrigin } from "@/mocks/security-origin";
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

const rowOf = (text: string) => screen.getByText(text).closest("tr")!;
const SLOW = { timeout: 10_000 }; // the first test of a page also waits for its code

beforeEach(() => {
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: false, media: query, addEventListener: () => undefined, removeEventListener: () => undefined, addListener: () => undefined, removeListener: () => undefined }));
  vi.stubGlobal("scrollTo", () => undefined);
});
afterEach(() => {
  resetMockOrigin();
  vi.unstubAllGlobals();
});

describe("DMARC reports", () => {
  it("shows the domains, what needs attention and which reports were left out", async () => {
    await open("/security/dmarc");
    const table = await screen.findByTestId("dmarc-domains", {}, SLOW);
    expect(within(table).getAllByTestId("dmarc-domain-row")).toHaveLength(3);
    expect(rowOf("shop.example")).toHaveTextContent(/1 unknown sender.*p=none.*12,400.*99\.5%/);
    expect(rowOf("news.example")).toHaveTextContent(/Ready for p=reject.*100%/);
    expect(rowOf("quiet.example")).toHaveTextContent("No report in 30 days");
    const box = screen.getByTestId("dmarc-mailbox");
    expect(box).toHaveTextContent("3 new reports · 1 known already · 1 about other domains");
    expect(box).toHaveTextContent("these domains are not proven: other.example");
  });

  it("never shows the password and asks for it when the account changes", async () => {
    const user = await open("/security/dmarc");
    const form = await screen.findByTestId("dmarc-settings", {}, SLOW);
    const password = within(form).getByLabelText("Password");
    expect(password).toHaveValue("");
    expect(password).not.toBeRequired();
    await user.clear(within(form).getByLabelText("Mail server"));
    await user.type(within(form).getByLabelText("Mail server"), "imap.other.example");
    expect(password).toBeRequired();
    await user.type(password, "app-pw");
    await user.click(within(form).getByRole("button", { name: "Save settings" }));
    await waitFor(() => expect(mockOrigin().dmarc.mailbox?.host).toBe("imap.other.example"));
    expect(password).toHaveValue("");
    await user.click(screen.getByRole("button", { name: "Read from the start" }));
    expect(mockOrigin().reads).toEqual([]);
    await user.click(screen.getByRole("button", { name: "Read every e-mail again" }));
    await waitFor(() => expect(mockOrigin().reads).toEqual([true]));
  });

  it("takes a report file", async () => {
    const user = await open("/security/dmarc");
    const input = await screen.findByLabelText("Report file", {}, SLOW);
    await user.upload(input, new File(["<feedback/>"], "r.xml", { type: "text/xml" }));
    expect(await screen.findByText("1 new report")).toBeInTheDocument();
    await user.upload(input, new File(["hello"], "r.xml", { type: "text/xml" }));
    expect(await screen.findByText(/no DMARC aggregate report/)).toBeInTheDocument();
  });

  it("lists the senders of a domain and allows one", async () => {
    const user = await open("/security/dmarc/shop.example");
    const table = await screen.findByTestId("dmarc-sources", {}, SLOW);
    expect(table.querySelector("b")).toBeNull();
    expect(rowOf("192.0.2.10")).toHaveTextContent("mail.shop.example · <b>Example Net</b>");
    expect(rowOf("192.0.2.40")).toHaveTextContent(/Passes partly.*99\.7%.*0%/);
    const unknown = rowOf("198.51.100.66");
    expect(unknown).toHaveTextContent("Unknown sender");
    await user.click(within(unknown).getByRole("button", { name: "Allow" }));
    const form = screen.getByTestId("dmarc-allow");
    expect(within(form).getByLabelText("Address or network")).toHaveValue("198.51.100.66");
    await user.click(within(form).getByRole("button", { name: "Allow" }));
    await waitFor(() => expect(rowOf("198.51.100.66")).toHaveTextContent("Allowed"));
    expect(screen.getByTestId("dmarc-allowed")).toHaveTextContent("198.51.100.66/32");
  });

  it("is not an error on an older server", async () => {
    server.use(http.get("*/api/v1/security/dmarc", () => HttpResponse.json({ error: { code: "not_found", message: "no such endpoint" } }, { status: 404 })));
    await open("/security/dmarc");
    expect(await screen.findByText(/does not offer this yet/, {}, SLOW)).toBeInTheDocument();
  });
});

describe("origin of programs", () => {
  it("shows in the preview what would be reported and says so before findings are switched on", async () => {
    const user = await open("/security/origin");
    expect(await screen.findByTestId("origin-would", {}, SLOW)).toHaveTextContent("2 programs or images would be findings");
    expect(screen.getByTestId("origin-overview")).toHaveTextContent("1 host has not said for 3 hours what runs on it");
    const table = await screen.findByTestId("origin-programs");
    expect(table.querySelector("b")).toBeNull();
    expect(rowOf("/opt/shop/api")).toHaveTextContent(/Changed without a build.*shop-api\.service.*Before: acme\/shop #41 \(0123456789ab\)/);
    expect(rowOf("/opt/py/python3")).toHaveTextContent("its code is not one file");
    expect(rowOf("registry.example.com/shop/web:42")).toHaveTextContent(/From a build.*acme\/shop #42/);

    const form = screen.getByTestId("origin-settings");
    await user.click(within(form).getByRole("radio", { name: /^On/ }));
    await user.click(within(form).getByRole("button", { name: "Save settings" }));
    expect(within(form).getByRole("alert")).toHaveTextContent("This opens 2 findings now");
    expect(mockOrigin().origin.state).toBe("preview");
    await user.click(within(form).getByRole("button", { name: "Switch on and open them" }));
    await waitFor(() => expect(mockOrigin().origin.state).toBe("on"));
  });

  it("accepts what runs only with a reason", async () => {
    const user = await open("/security/origin");
    const box = await screen.findByTestId("origin-accept", {}, SLOW);
    expect(within(box).getByRole("button", { name: "Accept 2" })).toBeDisabled();
    await user.type(within(box).getByLabelText("Accept what runs now"), "built before");
    await user.click(within(box).getByRole("button", { name: "Accept 2" }));
    await user.click(within(box).getByRole("button", { name: "Accept them for good" }));
    await waitFor(() => expect(rowOf("/opt/shop/api")).toHaveTextContent(/Accepted by .*: built before/));
  });

  it("filters on the server and writes the step for each CI", async () => {
    const user = await open("/security/origin");
    await screen.findByTestId("origin-programs", {}, SLOW);
    await user.selectOptions(screen.getByLabelText("Result"), "unknown");
    await waitFor(() => expect(screen.getAllByTestId("origin-row")).toHaveLength(1));
    expect(screen.getByTestId("build-step")).toHaveTextContent("GITHUB_SHA");
    await user.selectOptions(screen.getByLabelText("CI"), "jenkins");
    await user.selectOptions(screen.getByLabelText("It builds"), "image");
    expect(screen.getByTestId("build-step")).toHaveTextContent(/withCredentials.*RepoDigests.*GIT_COMMIT/);
  });

  it("is on the host's Security tab", async () => {
    await open(`/hosts/${HOST_IDS.web}?tab=security`);
    const table = await screen.findByTestId("origin-programs", {}, SLOW);
    expect(within(table).getAllByTestId("origin-row")).toHaveLength(4);
    expect(table).not.toHaveTextContent("registry.example.com");
  });
});
