// Inventory changes of a host (docs/contracts/api.md "Inventory changes", D-159).
import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import type { ListState } from "@/lib/list";
import { api, unwrap } from "./client";
import type { components } from "./schema.gen";

type S = components["schemas"];

export type InventoryChange = S["InventoryChange"];
export type InventoryChangeCategory = S["InventoryChangeCategory"];
export type InventoryChangeKind = S["InventoryChangeKind"];

export type ChangeSort = "time" | "category" | "key" | "kind" | "relevance";

export interface ChangeFilters {
  /** The last n days, up to the 90 that are kept. */
  days: number;
  category: "" | InventoryChangeCategory;
  kind: "" | InventoryChangeKind;
  /** Leave out what a package installation, upgrade or removal explains. */
  unexplained: boolean;
  q: string;
  /** Instead of the days: a range from the address, such as an incident's link. Unix ms. */
  window?: { from: number; to: number };
}

export const hostChangesQuery = (hostId: string, filters: ChangeFilters, list: ListState<ChangeSort>) =>
  queryOptions({
    queryKey: ["changes", hostId, filters, list],
    queryFn: async ({ signal }) => {
      const from = new Date(Date.now() - filters.days * 86_400_000).toISOString();
      return unwrap(
        await api.GET("/api/v1/hosts/{host_id}/changes", {
          params: {
            path: { host_id: hostId },
            query: {
              ...list,
              ...(filters.window ? { from: new Date(filters.window.from).toISOString(), to: new Date(filters.window.to).toISOString() } : { from }),
              ...(filters.category ? { category: filters.category } : {}),
              ...(filters.kind ? { kind: filters.kind } : {}),
              ...(filters.unexplained ? { explained: false } : {}),
              ...(filters.q.trim() ? { q: filters.q.trim() } : {}),
            },
          },
          signal,
        }),
      );
    },
    placeholderData: keepPreviousData,
    refetchInterval: 60_000,
  });
