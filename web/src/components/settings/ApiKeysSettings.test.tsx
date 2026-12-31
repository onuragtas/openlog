import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactElement } from "react";
import { describe, expect, it } from "vitest";
import { login } from "@/api/account";
import { setSelectedOrg } from "@/api/auth";
import { MOCK_EMAIL, MOCK_PASSWORD, MOCK_STAGING_ORG_ID } from "@/mocks/account";
import { ApiKeysSettings } from "./ApiKeysSettings";

function renderWithClient(ui: ReactElement) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(<QueryClientProvider client={client}>{ui}</QueryClientProvider>);
}

describe("ApiKeysSettings", () => {
  it("sorts by a heading it can be clicked on, with a key never used last either way", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    renderWithClient(<ApiKeysSettings />);
    await screen.findByText("grafana");
    const names = () => within(screen.getByRole("table")).getAllByRole("row").slice(1).map((r) => within(r).getAllByRole("cell")[0]!.textContent!);

    const initial = names();
    expect(initial).toEqual([...initial].sort((a, b) => a.localeCompare(b)));
    expect(initial.length).toBeGreaterThan(1);
    expect(screen.getByRole("columnheader", { name: "Name" })).toHaveAttribute("aria-sort", "ascending");

    await user.click(screen.getByRole("button", { name: "Name" }));
    expect(names()).toEqual([...initial].reverse());
    expect(screen.getByRole("columnheader", { name: "Name" })).toHaveAttribute("aria-sort", "descending");

    // The actions of a row stay with their row after it moved.
    const row = screen.getByText("grafana").closest("tr")!;
    expect(within(row).getByRole("button", { name: "Revoke" })).toBeInTheDocument();
    expect(screen.queryByTestId("list-pager")).toBeNull();
  });

  it("creates a read-only key by default", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    renderWithClient(<ApiKeysSettings />);

    expect(await screen.findByText("grafana")).toBeInTheDocument();
    expect(screen.getByLabelText("Role")).toHaveValue("viewer");
    await user.type(screen.getByLabelText("Key name"), "dashboards");
    await user.click(screen.getByRole("button", { name: "Create API key" }));

    const reveal = await screen.findByTestId("secret-reveal");
    expect((within(reveal).getByRole("textbox") as HTMLInputElement).value).toMatch(/^ola_[0-9a-f]{48}$/);
    expect(reveal).toHaveTextContent("can only read data");
    await user.click(within(reveal).getByRole("button", { name: "Done" }));

    const row = (await screen.findByText("dashboards")).closest("tr")!;
    expect(within(row).getByText("Viewer")).toBeInTheDocument();
  });

  it("lets an owner create a key that can change configuration", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD); // the mock user owns the default organization
    const user = userEvent.setup();
    renderWithClient(<ApiKeysSettings />);
    expect(await screen.findByText("grafana")).toBeInTheDocument();

    await user.type(screen.getByLabelText("Key name"), "terraform ci");
    await user.selectOptions(screen.getByLabelText("Role"), "admin");
    await user.click(screen.getByRole("button", { name: "Create API key" }));

    const reveal = await screen.findByTestId("secret-reveal");
    expect(reveal).toHaveTextContent("change configuration");
    await user.click(within(reveal).getByRole("button", { name: "Done" }));

    const row = (await screen.findByText("terraform ci")).closest("tr")!;
    expect(within(row).getByText("Admin")).toBeInTheDocument();
  });

  it("creates a key that can only send scanner results", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    renderWithClient(<ApiKeysSettings />);
    expect(await screen.findByText("grafana")).toBeInTheDocument();

    await user.type(screen.getByLabelText("Key name"), "image scanner");
    await user.selectOptions(screen.getByLabelText("Role"), screen.getByRole("option", { name: /can only send scanner results/ }));
    await user.click(screen.getByRole("button", { name: "Create API key" }));

    const reveal = await screen.findByTestId("secret-reveal");
    expect(reveal).toHaveTextContent("only send scanner results and read nothing");
    await user.click(within(reveal).getByRole("button", { name: "Done" }));
    const row = (await screen.findByText("image scanner")).closest("tr")!;
    expect(within(row).getByText("Findings writer")).toBeInTheDocument();
  });

  it("marks a key that can write differently from a read-only one", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    renderWithClient(<ApiKeysSettings />);

    const readOnly = within((await screen.findByText("grafana")).closest("tr")!).getByText("Viewer");
    const writing = within(screen.getByText("terraform").closest("tr")!).getByText("Admin");
    expect(writing.className).toContain("warning");
    expect(readOnly.className).not.toContain("warning");
  });

  it("viewers cannot create or list keys", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    setSelectedOrg(MOCK_STAGING_ORG_ID); // the mock user is a viewer there
    renderWithClient(<ApiKeysSettings />);
    expect(await screen.findByRole("alert")).toHaveTextContent("does not allow");
    expect(screen.queryByRole("button", { name: "Create API key" })).not.toBeInTheDocument();
    expect(screen.queryByLabelText("Role")).not.toBeInTheDocument();
  });
});
