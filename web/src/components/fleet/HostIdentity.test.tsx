import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from "@tanstack/react-router";
import { cleanup, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactNode } from "react";
import { beforeEach, describe, expect, it } from "vitest";
import { login } from "@/api/account";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { resetMockHostIdentity } from "@/mocks/host-identity";
import { HostIdentityMark, HostIdentityPanel } from "./HostIdentityPanel";
import { HostIdentitySection } from "./HostIdentitySection";

function show(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({ routeTree: createRootRoute({ component: () => ui }), history: createMemoryHistory({ initialEntries: ["/"] }) });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
}

beforeEach(async () => {
  resetMockHostIdentity();
  await login(MOCK_EMAIL, MOCK_PASSWORD);
});

describe("host identity", { timeout: 20_000 }, () => {
  it("shows waiting keys first and approves one after a confirmation", async () => {
    const user = userEvent.setup();
    show(<HostIdentitySection canManage />);
    const row = await screen.findByTestId("host-identity-row");
    expect(row).toHaveTextContent("db-1");
    const key = within(row).getByTestId("host-identity-other-key");
    expect(key).toHaveTextContent("c3c3 c3c3");
    await user.click(within(key).getByRole("button", { name: "Approve" }));
    await user.click(within(key).getByRole("button", { name: "Fingerprint matches, approve" }));
    expect(await screen.findByText("No key is waiting for a decision.")).toBeInTheDocument();
    await waitFor(() => expect(screen.getByTestId("host-identity-count-pending")).toHaveTextContent("0"));
  });

  it("lists hosts that get no passwords and approves one", async () => {
    const user = userEvent.setup();
    show(<HostIdentitySection canManage />);
    await user.selectOptions(await screen.findByLabelText("Show"), "unapproved");
    const row = await screen.findByText("queue-1").then((e) => e.closest("li")!);
    await user.click(within(row).getByText("queue-1").closest("summary")!);
    expect(within(row).getByTestId("host-identity-passwords")).toHaveTextContent("Not sent");
    await user.click(within(row).getByRole("button", { name: "Approve host" }));
    await user.click(within(row).getByRole("button", { name: "Fingerprint matches, approve" }));
    await waitFor(() => expect(screen.getByTestId("host-identity-count-unapproved")).toHaveTextContent("0"));
  });

  it("warns about what enforce would refuse, and asks before changing the mode", async () => {
    const user = userEvent.setup();
    show(<HostIdentitySection canManage />);
    const mode = await screen.findByLabelText("Mode");
    expect(mode).toHaveValue("observe");
    await user.selectOptions(mode, "enforce");
    expect(screen.getByRole("status")).toHaveTextContent("failed check in the last 24 hours: 2");
    await user.click(screen.getByRole("button", { name: "Change mode" }));
    await user.click(screen.getByRole("button", { name: "Enforce now" }));
    await waitFor(() => expect(screen.queryByRole("button", { name: "Change mode" })).not.toBeInTheDocument());
    expect(mode).toHaveValue("enforce");
  });

  it("offers no decision to a reader", async () => {
    show(<HostIdentitySection canManage={false} />);
    await screen.findByTestId("host-identity-row");
    expect(screen.getByLabelText("Mode")).toBeDisabled();
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });

  it("host page: a badge while all is well, and the card when somebody has to look", async () => {
    const both = (id: string) => (
      <>
        <HostIdentityMark hostId={id} />
        <HostIdentityPanel hostId={id} canManage />
      </>
    );
    show(both("9f3c2a71d4b84e0f8a6b1c2d3e4f5a6b"));
    expect(await screen.findByRole("link", { name: "Host identity: Verified" })).toBeInTheDocument();
    expect(screen.queryByTestId("host-identity-panel")).toBeNull();
    cleanup();
    show(both("unknown"));
    expect(await screen.findByRole("link", { name: "Host identity: Not verified" })).toBeInTheDocument();
    cleanup();
    show(both("h-reinstalled"));
    expect(await screen.findByTestId("host-identity-panel")).toBeInTheDocument();
    expect(screen.queryByTestId("host-identity-mark")).toBeNull();
  });
});
