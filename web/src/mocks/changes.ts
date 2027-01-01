// MSW handler for the inventory changes of a host (internal/api/changes.go, docs/contracts/api.md "Inventory changes").
import { http, HttpResponse } from "msw";
import type { InventoryChange } from "@/api/changes";
import { authenticate } from "./account";
import { formatTs, HOST_IDS } from "./fixtures";
import { pageOf } from "./list";

const HOUR = 3_600_000;
const now = Date.now();

const row = (ago: number, c: Omit<InventoryChange, "time" | "previous_time" | "related" | "deployments"> & Partial<InventoryChange>): InventoryChange => ({
  time: formatTs(now - ago),
  previous_time: formatTs(now - ago - HOUR),
  related: [],
  deployments: [],
  ...c,
});

const CHANGES: InventoryChange[] = [
  row(2 * HOUR, { category: "listening_port", key: "tcp:0.0.0.0:4444", kind: "added", old: null, new: { protocol: "tcp", address: "0.0.0.0", port: 4444, process_exe: "/tmp/x" }, explained_by: "" }),
  row(2 * HOUR, {
    category: "container", key: "shop/web", kind: "changed", old: { image: "shop:1.4.0" }, new: { image: "shop:1.5.0" }, explained_by: "",
    deployments: [{ service: "checkout", timestamp: formatTs(now - 2.5 * HOUR), t: now - 2.5 * HOUR, service_namespace: "shop", environment: "production", version: "1.5.0", previous_version: "1.4.0", initial: false, rollback: false }], during_deployment: true,
  }),
  row(26 * HOUR, {
    category: "package", key: "dpkg:nginx", kind: "changed", old: { name: "nginx", version: "1.22.1-9" }, new: { name: "nginx", version: "1.22.1-9+deb12u1" }, explained_by: "dpkg:nginx",
    related: [{ category: "systemd_unit", key: "nginx.service", kind: "changed", old: { exec_start: "/usr/sbin/nginx" }, new: { exec_start: "/usr/sbin/nginx -q" } }],
  }),
  row(20 * 24 * HOUR, { category: "user", key: "deploy", kind: "added", old: null, new: { name: "deploy", uid: 1001, shell: "/bin/bash" }, explained_by: "" }),
];

export const changeHandlers = [
  http.get("*/api/v1/hosts/:hostId/changes", ({ params, request }) => {
    const ctx = authenticate(request);
    if (ctx instanceof Response) return ctx;
    const url = new URL(request.url);
    const p = url.searchParams;
    const from = Date.parse(p.get("from") ?? "") || now - 7 * 24 * HOUR;
    const text = (p.get("q") ?? "").toLowerCase();
    const rows = (params.hostId === HOST_IDS.web ? CHANGES : []).filter(
      (c) =>
        Date.parse(c.time) >= from &&
        (!p.get("category") || c.category === p.get("category")) &&
        (!p.get("kind") || c.kind === p.get("kind")) &&
        (!p.has("explained") || (c.explained_by !== "") === (p.get("explained") === "true")) &&
        (!text || c.key.toLowerCase().includes(text) || c.related.some((r) => r.key.toLowerCase().includes(text))),
    );
    const list = pageOf(url, rows, { time: (c) => Date.parse(c.time), category: (c) => c.category, key: (c) => c.key, kind: (c) => c.kind, relevance: (c) => Number(c.explained_by !== "") + Number(c.during_deployment ?? false) }, { sort: "time", asc: ["category", "key", "kind", "relevance"], limit: 100 });
    return HttpResponse.json({ host_id: params.hostId, changes: list.rows, has_more: list.has_more });
  }),
];
