import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRootRoute, createRoute, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { login, loginCode, meQuery, pendingSignIn } from "@/api/account";
import { MOCK_CODE, MOCK_EMAIL, MOCK_PASSWORD, setMockTwoFactor } from "@/mocks/account";
import { needsTwoFactorSetup } from "@/components/TwoFactorNotice";
import { LoginPage } from "@/routes/login";
import { ThemeProvider } from "@/lib/theme";
import { SecuritySettings } from "./SecuritySettings";

function renderAt(path: string, component: () => React.ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const root = createRootRoute();
  const routes = [createRoute({ getParentRoute: () => root, path, component }), createRoute({ getParentRoute: () => root, path: "/alerts/incidents", component: () => <p>signed in</p> })];
  const router = createRouter({ routeTree: root.addChildren(routes), history: createMemoryHistory({ initialEntries: [path] }) });
  render(
    <QueryClientProvider client={client}>
      <ThemeProvider>
        <RouterProvider router={router} />
      </ThemeProvider>
    </QueryClientProvider>,
  );
  return client;
}

describe("two-factor sign-in", () => {
  it("is set up with the password and a code, shows the recovery codes once, and is turned off with both", async () => {
    await login(MOCK_EMAIL, MOCK_PASSWORD);
    const user = userEvent.setup();
    renderAt("/settings/security", SecuritySettings);

    await user.click(await screen.findByRole("button", { name: "Set up two-factor sign-in" }));
    await user.type(screen.getByLabelText("Your password"), MOCK_PASSWORD);
    await user.click(screen.getByRole("button", { name: "Next" }));
    // The picture is drawn in the page: nothing is loaded for it.
    const qr = await screen.findByRole("img", { name: "QR code for the authenticator app" });
    expect(qr.tagName.toLowerCase()).toBe("svg");
    expect(qr.querySelector("image")).toBeNull();
    expect(screen.getByTestId("totp-secret")).toHaveTextContent(/^JBSW Y3DP/);

    await user.type(screen.getByLabelText("Code from the app"), "000000");
    await user.click(screen.getByRole("button", { name: "Turn on" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("wrong code");
    await user.clear(screen.getByLabelText("Code from the app"));
    await user.type(screen.getByLabelText("Code from the app"), MOCK_CODE);
    await user.click(screen.getByRole("button", { name: "Turn on" }));
    const codes = await screen.findByTestId("recovery-codes");
    expect(within(codes).getAllByRole("listitem")).toHaveLength(10);
    await user.click(screen.getByRole("button", { name: "I have saved them" }));
    expect(await screen.findByText("10 recovery codes left")).toBeInTheDocument();
    expect(screen.queryByTestId("recovery-codes")).toBeNull();

    // The password form asks for a code from now on.
    expect(screen.getByLabelText("Code from the app or recovery code")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Turn off" }));
    const off = screen.getByLabelText("Your password").closest("form")!;
    await user.type(within(off).getByLabelText("Your password"), MOCK_PASSWORD);
    expect(within(off).getByRole("button", { name: "Turn off" })).toBeDisabled();
    await user.type(within(off).getByLabelText("Code from the app or recovery code"), MOCK_CODE);
    await user.click(within(off).getByRole("button", { name: "Turn off" }));
    expect(await screen.findByRole("button", { name: "Set up two-factor sign-in" })).toBeInTheDocument();
  });

  it("asks for the code after the password at the sign-in", async () => {
    setMockTwoFactor({ enabled: true });
    const user = userEvent.setup();
    renderAt("/login", LoginPage);
    await user.type(await screen.findByLabelText("Email"), MOCK_EMAIL);
    await user.type(screen.getByLabelText("Password"), MOCK_PASSWORD);
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    await user.type(await screen.findByLabelText("Code"), "000000");
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Wrong code");
    await user.type(screen.getByLabelText("Code"), MOCK_CODE);
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    expect(await screen.findByText("signed in")).toBeInTheDocument();
  });

  it("goes back to the password when the sign-in has expired", async () => {
    setMockTwoFactor({ enabled: true });
    const user = userEvent.setup();
    renderAt("/login", LoginPage);
    await user.type(await screen.findByLabelText("Email"), MOCK_EMAIL);
    await user.type(screen.getByLabelText("Password"), MOCK_PASSWORD);
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    await screen.findByLabelText("Code");
    setMockTwoFactor({ enabled: true }); // forgets the pending sign-in
    await user.type(screen.getByLabelText("Code"), MOCK_CODE);
    await user.click(screen.getByRole("button", { name: "Sign in" }));
    expect(await screen.findByLabelText("Password")).toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent("took too long");
  });

  it("knows when an organization lets nobody in before the setup", async () => {
    setMockTwoFactor({ enabled: false, required: true });
    const me = await login(MOCK_EMAIL, MOCK_PASSWORD);
    expect(needsTwoFactorSetup(me)).toBe(true);
    setMockTwoFactor({ enabled: true, required: true });
    expect(needsTwoFactorSetup(await new QueryClient().fetchQuery(meQuery()))).toBe(false);
    const token = pendingSignIn(await login(MOCK_EMAIL, MOCK_PASSWORD).catch((e: unknown) => e));
    expect(token).toMatch(/^olq_/);
    expect(needsTwoFactorSetup(await loginCode(token!, MOCK_CODE))).toBe(false);
  });
});
