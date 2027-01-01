import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http } from "msw";
import { beforeEach, describe, expect, it } from "vitest";
import { login } from "@/api/account";
import { exposedPorts, parsePorts } from "@/lib/security";
import { ThemeProvider } from "@/lib/theme";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { resetMockAttacks } from "@/mocks/security-attacks";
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
  return { router, user: userEvent.setup() };
}

beforeEach(() => resetMockAttacks());

const slow = { timeout: 10_000 };

describe("ports", () => {
  it("are read as people write them", () => {
    expect(parsePorts("443, 22 80,22")).toEqual([22, 80, 443]);
    expect(parsePorts("")).toEqual([]);
    for (const bad of ["0", "70000", "ssh", "80-90", "1.5"]) expect(parsePorts(bad)).toBeNull();
  });

  it("that nobody allowed come first", () => {
    expect(exposedPorts({ ports: [22, 443, 5432] }, [22, 443]).map((p) => p.port)).toEqual([5432, 22, 443]);
  });
});

describe("what the internet reaches", () => {
  it("lists the addresses and saves what is allowed", async () => {
    const sent: unknown[] = [];
    server.use(
      http.put("*/api/v1/security/exposure", async ({ request }) => {
        sent.push(await request.clone().json());
        return undefined;
      }),
    );
    const { user } = await open("/security/settings");
    const form = await screen.findByTestId("exposure-settings", {}, slow);
    const table = within(form).getByTestId("exposed-addresses");
    expect(table).toHaveTextContent("5432");
    expect(table).toHaveTextContent("<b>db-1</b>");
    expect(table).toHaveTextContent("Not asked yet");
    const ports = within(form).getByLabelText("Allowed ports");
    await user.clear(ports);
    await user.type(ports, "22, x");
    expect(within(form).getByRole("button", { name: "Save" })).toBeDisabled();
    await user.clear(ports);
    await user.type(ports, "443, 5432");
    await user.type(within(form).getByLabelText("Further public addresses"), "10.0.0.1");
    await user.click(within(form).getByRole("button", { name: "Save" }));
    expect(await within(form).findByText(/is not one public IP address/)).toBeInTheDocument();
    await user.clear(within(form).getByLabelText("Further public addresses"));
    await user.click(within(form).getByRole("checkbox"));
    await user.click(within(form).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(sent[1]).toEqual({ enabled: false, addresses: [], allowed_ports: [443, 5432] }));
  });
});
