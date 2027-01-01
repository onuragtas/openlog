import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRootRoute, createRouter, RouterProvider } from "@tanstack/react-router";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { expect, it } from "vitest";
import { login } from "@/api/account";
import { MOCK_EMAIL, MOCK_PASSWORD } from "@/mocks/account";
import { server } from "@/mocks/server";
import { MembersSettings } from "./MembersSettings";

function renderMembers() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({ routeTree: createRootRoute({ component: MembersSettings }), history: createMemoryHistory() });
  return render(<QueryClientProvider client={client}><RouterProvider router={router} /></QueryClientProvider>);
}

it("names the API keys a lower role cost the member", async () => {
  await login(MOCK_EMAIL, MOCK_PASSWORD);
  server.use(
    http.patch("*/api/v1/members/:id", () =>
      HttpResponse.json({ revoked_api_keys: [{ id: "k9", name: "deploy bot", prefix: "ola_12345678", role: "admin", scope: "write" }] }),
    ),
  );
  const user = userEvent.setup();
  renderMembers();
  const select = (await screen.findAllByRole("combobox", { name: /^Role of / })).find((s) => !(s as HTMLSelectElement).name && (s as HTMLSelectElement).value !== "owner")!;
  await user.selectOptions(select, "viewer");
  const notice = await screen.findByTestId("revoked-keys");
  expect(notice).toHaveTextContent("deploy bot");
  expect(notice).toHaveTextContent("ola_12345678");
});
