import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Loader2, UserPlus } from "lucide-react";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  authConfigQuery,
  createInvitation,
  invitationLink,
  invitationsQuery,
  meQuery,
  membersQuery,
  removeMember,
  resetMemberTwoFactor,
  resendInvitation,
  revokeInvitation,
  updateMemberRole,
  useMe,
  type Invitation,
  type Member,
} from "@/api/account";
import { setSelectedOrg } from "@/api/auth";
import { assignableRoles, can, ROLES, type Role } from "@/api/roles";
import { ListPager } from "@/components/ListPager";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { SortableHead, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { WriteGuard } from "@/components/ReadOnly";
import { timeOf, useLocalList } from "@/lib/list";
import { usePermissions } from "@/lib/org-writable";
import { ConfirmButton } from "./ConfirmButton";
import { DateTimeText, FormError, SettingsSection } from "./common";
import { SecretReveal } from "./SecretReveal";

// ROLES has the most rights first, which is how a list of people reads.
const roleRank = (role: Role) => ROLES.indexOf(role);

const MEMBER_COLUMNS = {
  member: (m: Member) => m.name || m.email,
  role: (m: Member) => roleRank(m.role),
  joined: (m: Member) => timeOf(m.joined_at),
};

const INVITATION_COLUMNS = {
  email: (i: Invitation) => i.email,
  role: (i: Invitation) => roleRank(i.role),
  invited_by: (i: Invitation) => i.invited_by_email,
  expires: (i: Invitation) => timeOf(i.expires_at),
  last_sent: (i: Invitation) => timeOf(i.last_sent_at),
};

export function MembersSettings() {
  const { t } = useTranslation();
  const id = useId();
  const qc = useQueryClient();
  const navigate = useNavigate();
  const me = useMe().data;
  const role = me?.role ?? null;
  const myId = me?.user?.id;
  const perms = usePermissions();
  const canManage = perms.can("members.manage");
  // Invitations stay readable in a read-only (suspended) organization; creating and revoking them does not.
  const canInvite = perms.can("invitations.manage");
  const members = useQuery(membersQuery());
  const invitations = useQuery({ ...invitationsQuery(), enabled: can(role, "invitations.manage") });
  const memberList = useLocalList(members.data, MEMBER_COLUMNS, "member", "asc", 50, "MembersSettings.memberList");
  const invitationList = useLocalList(invitations.data, INVITATION_COLUMNS, "expires", "asc", 50, "MembersSettings.invitationList");
  const emailEnabled = useQuery(authConfigQuery()).data?.email_enabled === true;

  const [email, setEmail] = useState("");
  const [inviteRole, setInviteRole] = useState<Role>("member");
  const [invited, setInvited] = useState<{ email: string; link: string; emailSent: boolean; resent: boolean } | null>(null);

  const refresh = () => {
    void qc.invalidateQueries({ queryKey: membersQuery().queryKey });
    void qc.invalidateQueries({ queryKey: meQuery().queryKey });
  };
  const update = useMutation({
    mutationFn: (v: { userId: string; role: Role; email: string }) => updateMemberRole(v.userId, v.role),
    onSettled: refresh,
  });
  const remove = useMutation({
    mutationFn: (userId: string) => removeMember(userId),
    onSuccess: (_data, userId) => {
      if (userId === myId) {
        // Left the organization: continue in the default one.
        setSelectedOrg(null);
        qc.clear();
        void navigate({ to: "/hosts" });
      }
    },
    onSettled: refresh,
  });
  const invite = useMutation({
    mutationFn: (v: { email: string; role: Role }) => createInvitation(v.email, v.role),
    onSuccess: (res) => {
      setInvited({ email: res.invitation.email, link: invitationLink(res.token), emailSent: res.email_sent, resent: false });
      setEmail("");
      void qc.invalidateQueries({ queryKey: invitationsQuery().queryKey });
    },
  });
  const resend = useMutation({
    mutationFn: (invitationId: string) => resendInvitation(invitationId),
    onSuccess: (res) => setInvited({ email: res.invitation.email, link: invitationLink(res.token), emailSent: res.email_sent, resent: true }),
    onSettled: () => void qc.invalidateQueries({ queryKey: invitationsQuery().queryKey }),
  });
  const revealLabel = (inv: NonNullable<typeof invited>) =>
    inv.emailSent
      ? t("settings.members.inviteEmailed", { email: inv.email })
      : emailEnabled
        ? t("settings.members.inviteEmailFailed", { email: inv.email })
        : inv.resent
          ? t("settings.members.resendLink", { email: inv.email })
          : t("settings.members.inviteLink", { email: inv.email });
  const revoke = useMutation({
    mutationFn: (invitationId: string) => revokeInvitation(invitationId),
    onSettled: () => void qc.invalidateQueries({ queryKey: invitationsQuery().queryKey }),
  });
  const resetFactor = useMutation({ mutationFn: (userId: string) => resetMemberTwoFactor(userId), onSettled: refresh });
  // Older servers, and a caller who manages nobody, get no answer to who has one.
  const showsFactor = (members.data ?? []).some((m) => m.two_factor !== undefined);

  return (
    <div className="flex flex-col gap-4">
      <SettingsSection title={t("settings.members.title")} description={t("settings.members.description")}>
        <FormError error={update.error ?? remove.error ?? resetFactor.error} />
        {update.isSuccess && update.data.length > 0 && (
          <div role="status" data-testid="revoked-keys" className="rounded-md border border-warning/50 bg-warning/10 p-3 text-sm">
            <p>{t("settings.members.keysRevoked", { email: update.variables.email })}</p>
            <ul className="mt-1 list-disc pl-5">
              {update.data.map((k) => (
                <li key={k.id}>
                  {k.name} <code className="font-mono text-xs">{k.prefix}…</code> ({t(`settings.roles.${k.role}`)})
                </li>
              ))}
            </ul>
          </div>
        )}
        {members.isPending ? (
          <LoadingState />
        ) : members.isError ? (
          <ErrorState error={members.error} onRetry={() => void members.refetch()} />
        ) : members.data.length === 0 ? (
          <EmptyState>{t("settings.members.empty")}</EmptyState>
        ) : (
          <>
            <Table mobile="stack">
              <TableHeader>
                <TableRow>
                  <SortableHead column="member" defaultDir="asc" {...memberList.head}>{t("settings.columns.member")}</SortableHead>
                  <SortableHead column="role" defaultDir="asc" {...memberList.head}>{t("settings.columns.role")}</SortableHead>
                  {showsFactor && <TableHead>{t("settings.twoFactor.title")}</TableHead>}
                  <SortableHead column="joined" className="hidden md:table-cell" {...memberList.head}>{t("settings.columns.joined")}</SortableHead>
                  <TableHead>
                    <span className="sr-only">{t("settings.columns.actions")}</span>
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {memberList.visible.map((m) => {
                  const options = assignableRoles(role, m.role);
                  const self = m.user_id === myId;
                  return (
                    <TableRow key={m.user_id}>
                      <TableCell>
                        <div className="font-medium">
                          {m.name || m.email}
                          {self && <span className="ml-1 text-xs font-normal text-muted-foreground">({t("settings.you")})</span>}
                        </div>
                        {m.name && <div className="text-xs text-muted-foreground">{m.email}</div>}
                      </TableCell>
                      <TableCell>
                        {options.length > 0 ? (
                          <NativeSelect
                            aria-label={t("settings.members.roleFor", { email: m.email })}
                            value={m.role}
                            disabled={update.isPending}
                            onChange={(e) => update.mutate({ userId: m.user_id, role: e.target.value as Role, email: m.email })}
                          >
                            {options.map((r) => (
                              <option key={r} value={r}>
                                {t(`settings.roles.${r}`)}
                              </option>
                            ))}
                          </NativeSelect>
                        ) : (
                          <Badge variant="secondary">{t(`settings.roles.${m.role}`)}</Badge>
                        )}
                      </TableCell>
                      {showsFactor && (
                        <TableCell label={t("settings.twoFactor.title")}>
                          <span className="inline-flex flex-wrap items-center gap-1">
                            <Badge variant={m.two_factor ? "success" : "muted"}>{m.two_factor ? t("settings.twoFactor.on") : t("settings.twoFactor.off")}</Badge>
                            {m.two_factor && !self && canManage && (m.role !== "owner" || role === "owner") && (
                              <ConfirmButton
                                label={t("settings.twoFactor.reset")}
                                confirmLabel={t("settings.twoFactor.confirmReset")}
                                pending={resetFactor.isPending && resetFactor.variables === m.user_id}
                                onConfirm={() => resetFactor.mutate(m.user_id)}
                              />
                            )}
                          </span>
                        </TableCell>
                      )}
                      <TableCell label={t("settings.columns.joined")} className="hidden md:table-cell">
                        <DateTimeText value={m.joined_at} />
                      </TableCell>
                      <TableCell className="text-right">
                        {self ? (
                          <WriteGuard>
                            <ConfirmButton label={t("settings.leave")} confirmLabel={t("settings.confirmLeave")} pending={remove.isPending} onConfirm={() => remove.mutate(m.user_id)} />
                          </WriteGuard>
                        ) : (
                          canManage &&
                          (m.role !== "owner" || role === "owner") && (
                            <ConfirmButton label={t("settings.remove")} confirmLabel={t("settings.confirmRemove")} pending={remove.isPending} onConfirm={() => remove.mutate(m.user_id)} />
                          )
                        )}
                      </TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
            <ListPager list={memberList} count={memberList.visible.length} hasMore={memberList.hasMore} />
          </>
        )}
      </SettingsSection>

      {canInvite && (
        <SettingsSection
          title={t("settings.members.inviteTitle")}
          description={emailEnabled ? t("settings.members.inviteDescriptionEmail") : t("settings.members.inviteDescription")}
        >
          <form
            className="flex flex-wrap items-end gap-2"
            onSubmit={(e) => {
              e.preventDefault();
              if (email.trim() !== "") invite.mutate({ email: email.trim(), role: inviteRole });
            }}
          >
            <div className="flex min-w-60 flex-1 flex-col gap-1.5">
              <Label htmlFor={`${id}-email`}>{t("settings.members.email")}</Label>
              <Input id={`${id}-email`} type="email" value={email} placeholder={t("settings.members.emailPlaceholder")} onChange={(e) => setEmail(e.target.value)} />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor={`${id}-role`}>{t("settings.members.role")}</Label>
              <NativeSelect id={`${id}-role`} value={inviteRole} onChange={(e) => setInviteRole(e.target.value as Role)}>
                {ROLES.filter((r) => r !== "owner" || role === "owner").map((r) => (
                  <option key={r} value={r}>
                    {t(`settings.roles.${r}`)}
                  </option>
                ))}
              </NativeSelect>
            </div>
            <Button type="submit" disabled={invite.isPending || email.trim() === ""}>
              {invite.isPending ? <Loader2 className="animate-spin" aria-hidden="true" /> : <UserPlus aria-hidden="true" />}
              {t("settings.members.invite")}
            </Button>
          </form>
          <FormError error={invite.error ?? revoke.error ?? resend.error} />
          {invited && (
            <SecretReveal
              label={revealLabel(invited)}
              secret={invited.link}
              note={t("settings.members.inviteLinkNote")}
              onDone={() => setInvited(null)}
            />
          )}
          <h3 className="mt-2 text-sm font-semibold">{t("settings.members.pendingTitle")}</h3>
          {invitations.isPending ? (
            <LoadingState />
          ) : invitations.isError ? (
            <ErrorState error={invitations.error} onRetry={() => void invitations.refetch()} />
          ) : invitations.data.length === 0 ? (
            <p className="text-sm text-muted-foreground">{t("settings.members.pendingEmpty")}</p>
          ) : (
            <>
              <Table mobile="stack">
                <TableHeader>
                  <TableRow>
                    <SortableHead column="email" defaultDir="asc" {...invitationList.head}>{t("settings.columns.email")}</SortableHead>
                    <SortableHead column="role" defaultDir="asc" {...invitationList.head}>{t("settings.columns.role")}</SortableHead>
                    <SortableHead column="invited_by" defaultDir="asc" className="hidden md:table-cell" {...invitationList.head}>{t("settings.columns.invitedBy")}</SortableHead>
                    <SortableHead column="expires" defaultDir="asc" {...invitationList.head}>{t("settings.columns.expires")}</SortableHead>
                    {emailEnabled && <SortableHead column="last_sent" className="hidden md:table-cell" {...invitationList.head}>{t("settings.members.lastSent")}</SortableHead>}
                    <TableHead>
                      <span className="sr-only">{t("settings.columns.actions")}</span>
                    </TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {invitationList.visible.map((inv) => (
                    <TableRow key={inv.id}>
                      <TableCell className="max-md:w-auto max-md:break-all">{inv.email}</TableCell>
                      <TableCell className="max-md:w-auto">
                        <Badge variant="secondary">{t(`settings.roles.${inv.role}`)}</Badge>
                      </TableCell>
                      <TableCell label={t("settings.columns.invitedBy")} className="hidden break-all md:table-cell">
                        {inv.invited_by_email}
                      </TableCell>
                      <TableCell label={t("settings.columns.expires")}>
                        {inv.expired ? <Badge variant="warning">{t("settings.expired")}</Badge> : <DateTimeText value={inv.expires_at} relative />}
                      </TableCell>
                      {emailEnabled && (
                        <TableCell label={t("settings.members.lastSent")} className="hidden md:table-cell">
                          {inv.last_sent_at ? <DateTimeText value={inv.last_sent_at} relative /> : <span className="text-muted-foreground">{t("settings.members.notSent")}</span>}
                        </TableCell>
                      )}
                      <TableCell className="text-right">
                        <span className="inline-flex flex-wrap justify-end gap-1">
                          <Button type="button" variant="outline" size="sm" disabled={resend.isPending} onClick={() => resend.mutate(inv.id)}>
                            {t("settings.members.resend")}
                          </Button>
                          <ConfirmButton label={t("settings.revoke")} confirmLabel={t("settings.confirmRevoke")} pending={revoke.isPending} onConfirm={() => revoke.mutate(inv.id)} />
                        </span>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
              <ListPager list={invitationList} count={invitationList.visible.length} hasMore={invitationList.hasMore} />
            </>
          )}
        </SettingsSection>
      )}
    </div>
  );
}
