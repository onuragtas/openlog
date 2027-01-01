import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { KeyRound, Loader2, Plus } from "lucide-react";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiKeysQuery, createApiKey, revokeApiKey, useMe, type ApiKey, type ApiKeyRole } from "@/api/account";
import { ListPager } from "@/components/ListPager";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { SortableHead, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useNow } from "@/lib/hooks";
import { timeOf, useLocalList } from "@/lib/list";
import { usePermissions } from "@/lib/org-writable";
import { ConfirmButton } from "./ConfirmButton";
import { DateTimeText, FormError, SettingsSection } from "./common";
import { SecretReveal } from "./SecretReveal";
import { parseApiTime } from "./time";

const EXPIRY = ["never", "d30", "d90", "d365"] as const;
type Expiry = (typeof EXPIRY)[number];
const EXPIRY_DAYS: Record<Expiry, number | null> = { never: null, d30: 30, d90: 90, d365: 365 };
/**
 * Key roles, weakest first; "viewer" only reads and stays the default (D-133). findings_writer and scanner read nothing: they are for a scanner
 * of your own (D-161) and for openlog-scanner (D-162). security_reader reads findings too and changes nothing (D-169).
 * build_writer says what a CI built (D-176).
 */
const KEY_ROLES: readonly ApiKeyRole[] = ["viewer", "security_reader", "member", "admin", "findings_writer", "scanner", "build_writer"];
const USAGE = { viewer: "settings.apiKeys.usageRead", member: "settings.apiKeys.usageWriting", admin: "settings.apiKeys.usageWriting", findings_writer: "settings.apiKeys.usageFindings", scanner: "settings.apiKeys.usageScanner", security_reader: "settings.apiKeys.usageSecurityReader", build_writer: "settings.apiKeys.usageBuilds" } as const;

const KEY_COLUMNS = {
  name: (k: ApiKey) => k.name,
  role: (k: ApiKey) => k.role,
  created_by: (k: ApiKey) => k.created_by_email,
  last_used: (k: ApiKey) => timeOf(k.last_used_at),
  expires: (k: ApiKey) => timeOf(k.expires_at),
  status: (k: ApiKey) => (k.revoked_at ? 1 : 0),
};

export function ApiKeysSettings() {
  const { t } = useTranslation();
  const id = useId();
  const qc = useQueryClient();
  const now = useNow();
  const me = useMe().data;
  const perms = usePermissions();
  const canCreate = perms.can("api_keys.create");
  // Only admins and owners may hand a key a role that writes; everyone else creates read-only keys.
  const canCreateWriting = perms.can("api_keys.create_writing");
  const canRevokeAny = perms.can("api_keys.revoke_any");
  const keys = useQuery(apiKeysQuery());
  const list = useLocalList(keys.data, KEY_COLUMNS, "name", "asc", 50, "ApiKeysSettings");
  const [name, setName] = useState("");
  const [role, setRole] = useState<ApiKeyRole>("viewer");
  const [expiry, setExpiry] = useState<Expiry>("d90");
  const [created, setCreated] = useState<{ name: string; key: string; role: ApiKeyRole } | null>(null);

  const invalidate = () => void qc.invalidateQueries({ queryKey: apiKeysQuery().queryKey });
  const create = useMutation({
    mutationFn: (v: { name: string; role: ApiKeyRole; expiry: Expiry }) => {
      const days = EXPIRY_DAYS[v.expiry];
      return createApiKey(v.name, v.role, days === null ? null : new Date(Date.now() + days * 86_400_000).toISOString());
    },
    onSuccess: (res) => {
      setCreated({ name: res.api_key.name, key: res.key, role: res.api_key.role });
      setName("");
      invalidate();
    },
  });
  const revoke = useMutation({ mutationFn: (keyId: string) => revokeApiKey(keyId), onSettled: invalidate });

  const status = (k: ApiKey) =>
    k.revoked_at ? (
      <Badge variant="muted">{t("settings.revoked")}</Badge>
    ) : k.expires_at && parseApiTime(k.expires_at) <= now ? (
      <Badge variant="warning">{t("settings.expired")}</Badge>
    ) : (
      <Badge variant="success">{t("settings.active")}</Badge>
    );
  /** A key that can change configuration is marked; a read-only one stays quiet. */
  const roleBadge = (k: ApiKey) => <Badge variant={k.scope === "write" ? "warning" : "muted"}>{t(`settings.roles.${k.role}`)}</Badge>;
  const canRevoke = (k: ApiKey) => !k.revoked_at && perms.writable && (canRevokeAny || k.created_by_user_id === me?.user?.id);

  return (
    <div className="flex flex-col gap-4">
      <SettingsSection title={t("settings.apiKeys.title")} description={t("settings.apiKeys.description")}>
        {canCreate && (
          <form
            className="flex flex-wrap items-end gap-2"
            onSubmit={(e) => {
              e.preventDefault();
              if (name.trim() !== "") create.mutate({ name: name.trim(), role, expiry });
            }}
          >
            <div className="flex min-w-60 flex-1 flex-col gap-1.5">
              <Label htmlFor={`${id}-name`}>{t("settings.apiKeys.name")}</Label>
              <Input id={`${id}-name`} value={name} maxLength={200} placeholder={t("settings.apiKeys.namePlaceholder")} onChange={(e) => setName(e.target.value)} />
            </div>
            {canCreateWriting && (
              <div className="flex min-w-0 max-w-full flex-col gap-1.5">
                <Label htmlFor={`${id}-role`}>{t("settings.apiKeys.role")}</Label>
                <NativeSelect id={`${id}-role`} className="max-w-full" value={role} onChange={(e) => setRole(e.target.value as ApiKeyRole)}>
                  {KEY_ROLES.map((r) => (
                    <option key={r} value={r}>
                      {r === "findings_writer" ? t("settings.apiKeys.findingsWriterOption") : r === "scanner" ? t("settings.apiKeys.scannerOption") : r === "security_reader" ? t("settings.apiKeys.securityReaderOption") : r === "build_writer" ? t("settings.apiKeys.buildWriterOption") : t(`settings.roles.${r}`)}
                    </option>
                  ))}
                </NativeSelect>
              </div>
            )}
            <div className="flex flex-col gap-1.5">
              <Label htmlFor={`${id}-expiry`}>{t("settings.apiKeys.expiry")}</Label>
              <NativeSelect id={`${id}-expiry`} value={expiry} onChange={(e) => setExpiry(e.target.value as Expiry)}>
                {EXPIRY.map((x) => (
                  <option key={x} value={x}>
                    {t(`settings.apiKeys.expiryOptions.${x}`)}
                  </option>
                ))}
              </NativeSelect>
            </div>
            <Button type="submit" disabled={create.isPending || name.trim() === ""}>
              {create.isPending ? <Loader2 className="animate-spin" aria-hidden="true" /> : <Plus aria-hidden="true" />}
              {t("settings.apiKeys.create")}
            </Button>
          </form>
        )}
        <FormError error={create.error ?? revoke.error} />
        {created && (
          <SecretReveal
            label={t("settings.apiKeys.created", { name: created.name })}
            secret={created.key}
            note={t(USAGE[created.role])}
            onDone={() => setCreated(null)}
          />
        )}
      </SettingsSection>

      <div className="rounded-xl border bg-card">
        {keys.isPending ? (
          <LoadingState />
        ) : keys.isError ? (
          <ErrorState error={keys.error} onRetry={() => void keys.refetch()} />
        ) : keys.data.length === 0 ? (
          <EmptyState icon={<KeyRound className="size-5" aria-hidden="true" />}>{t("settings.apiKeys.empty")}</EmptyState>
        ) : (
          <>
            <Table mobile="stack">
              <TableHeader>
                <TableRow>
                  <SortableHead column="name" defaultDir="asc" {...list.head}>{t("settings.columns.name")}</SortableHead>
                  <TableHead>{t("settings.columns.key")}</TableHead>
                  <SortableHead column="role" defaultDir="asc" {...list.head}>{t("settings.columns.role")}</SortableHead>
                  <SortableHead column="created_by" defaultDir="asc" className="hidden lg:table-cell" {...list.head}>{t("settings.columns.createdBy")}</SortableHead>
                  <SortableHead column="last_used" className="hidden md:table-cell" {...list.head}>{t("settings.columns.lastUsed")}</SortableHead>
                  <SortableHead column="expires" defaultDir="asc" className="hidden md:table-cell" {...list.head}>{t("settings.columns.expires")}</SortableHead>
                  <SortableHead column="status" defaultDir="asc" {...list.head}>{t("settings.columns.status")}</SortableHead>
                  <TableHead>
                    <span className="sr-only">{t("settings.columns.actions")}</span>
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {list.visible.map((k) => (
                  <TableRow key={k.id}>
                    <TableCell className="font-medium">{k.name}</TableCell>
                    <TableCell label={t("settings.columns.key")}>
                      <code className="font-mono text-xs">{k.prefix}</code>
                      <span aria-hidden="true">…</span>
                    </TableCell>
                    <TableCell label={t("settings.columns.role")} className="max-md:w-auto">
                      {roleBadge(k)}
                    </TableCell>
                    <TableCell label={t("settings.columns.createdBy")} className="hidden break-all lg:table-cell">
                      {k.created_by_email || "–"}
                    </TableCell>
                    <TableCell label={t("settings.columns.lastUsed")} className="hidden md:table-cell">
                      <DateTimeText value={k.last_used_at} relative />
                    </TableCell>
                    <TableCell label={t("settings.columns.expires")} className="hidden md:table-cell">
                      <DateTimeText value={k.expires_at} />
                    </TableCell>
                    <TableCell className="max-md:w-auto">{status(k)}</TableCell>
                    <TableCell className="text-right">
                      {canRevoke(k) && (
                        <ConfirmButton
                          label={t("settings.revoke")}
                          confirmLabel={t("settings.confirmRevoke")}
                          pending={revoke.isPending && revoke.variables === k.id}
                          onConfirm={() => revoke.mutate(k.id)}
                        />
                      )}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
            <ListPager list={list} count={list.visible.length} hasMore={list.hasMore} />
          </>
        )}
      </div>
    </div>
  );
}
