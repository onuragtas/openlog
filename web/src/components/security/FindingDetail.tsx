// One finding: what it is, what proves it, what happened to it and what can be done about it (docs/contracts/security.md §3, D-161).
// Router-free: the page passes the callbacks. Reading a finding is audited by the server, so it is fetched once per visit and once more
// after a change whose answer is not the finding (api/security.ts securityFindingQuery).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Server } from "lucide-react";
import { useId, useRef, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { membersQuery } from "@/api/account";
import {
  addSecurityFindingNote,
  assignSecurityFinding,
  revokeSecurityException,
  SECURITY_LISTS_KEY,
  securityFindingKey,
  securityFindingQuery,
  setSecurityFindingStatus,
  type SecurityFindingDetail,
  type SecurityHistoryEntry,
} from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { parseApiTime } from "@/components/settings/time";
import { ErrorState, LoadingState } from "@/components/StateViews";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { translateOptional } from "@/i18n/dynamic";
import { formatDateTime, formatNumber } from "@/lib/format";
import { openInApp } from "@/lib/links";
import { allowedActions, deploymentText, subjectText } from "@/lib/security";
import { findingTitle, ruleText } from "@/lib/rule-text";
import { AcceptRiskForm } from "./AcceptRiskForm";
import { BlockForm } from "./BlockForm";
import { AllowForm } from "./AllowForm";
import { ExpectedForm } from "./ExpectedForm";
import { PatternForm } from "./PatternForm";
import { SystemLogHint } from "./SystemLogHint";
import { FindingAddresses, FindingContext } from "./FindingContext";
import { HostEvidence } from "./HostEvidence";
import { FindingTimeline } from "./FindingTimeline";
import { ReviewSection } from "./ReviewSection";
import { DeploymentLabel, DueText, FindingStatusBadge, OutsideText, ReferenceList, SecuritySeverityBadge, SourceNotice } from "./parts";

export interface FindingDetailProps {
  id: string;
  onOpenHost: (hostId: string) => void;
  onOpenTrace: (traceId: string) => void;
  onOpenFinding: (id: string) => void;
  /** Opens the form for blocking this address of the finding: a button in a message leads here (security.Store.BlockLink). */
  block?: string;
  onOpenAttack: (id: string) => void;
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="min-w-0">
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className="text-sm [overflow-wrap:anywhere]">{children}</dd>
    </div>
  );
}

/** The server stops counting an event here. */
const MAX_EVENT_OCCURRENCES = 1000;

/** A value of a history entry in words where openlog wrote it, and as it is otherwise. */
function detailText(key: string, v: unknown, locale: string): string {
  if (typeof v !== "string") return JSON.stringify(v);
  if (key === "verdict") return translateOptional(`security.review.verdicts.${v}`, v);
  if (key === "error") return translateOptional(`security.review.errors.${v}`, v);
  if (key === "severity") return translateOptional(`security.severity.${v}`, v);
  if (key === "reason") return translateOptional(`security.history.reasons.${v}`, v);
  if (key === "expires_at" && !Number.isNaN(parseApiTime(v))) return formatDateTime(parseApiTime(v), locale);
  return v || "–";
}

function HistoryEntry({ entry }: { entry: SecurityHistoryEntry }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const actor = entry.actor_email || (entry.actor_api_key_name ? t("security.history.apiKey", { name: entry.actor_api_key_name }) : t("security.history.system"));
  const details = Object.entries(entry.details ?? {});
  return (
    <li className="flex flex-col gap-1 border-l-2 pl-3" data-testid="history-entry">
      <p className="text-sm">
        <span className="font-medium">{translateOptional(`security.history.kinds.${entry.kind}`, entry.kind)}</span>
        <span className="text-muted-foreground">
          {" · "}
          {actor}
          {" · "}
          <DateTimeText value={entry.at} />
        </span>
      </p>
      {entry.note && <OutsideText>{entry.note}</OutsideText>}
      {details.length > 0 && (
        <p className="text-xs text-muted-foreground [overflow-wrap:anywhere]">
          {details.map(([k, v]) => `${translateOptional(`security.history.details.${k}`, k)}: ${detailText(k, v, locale)}`).join(" · ")}
        </p>
      )}
    </li>
  );
}

export function FindingDetail({ id, ...open }: FindingDetailProps) {
  const q = useQuery(securityFindingQuery(id));
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  return <FindingView finding={q.data} {...open} />;
}

function FindingView({ finding: f, onOpenHost, onOpenTrace, onOpenFinding, onOpenAttack, block }: { finding: SecurityFindingDetail } & Omit<FindingDetailProps, "id">) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const uid = useId();
  const queryClient = useQueryClient();
  const members = useQuery({ ...membersQuery(), retry: false });
  const [accepting, setAccepting] = useState(false);
  const [expecting, setExpecting] = useState(false);
  const [everywhere, setEverywhere] = useState(false);
  const [closed, setClosed] = useState(0);
  const [note, setNote] = useState("");
  const addresses = f.blockable_addresses ?? []; // missing from older servers
  const [blocking, setBlocking] = useState(block !== undefined && addresses.length > 0);

  const refreshLists = () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
  /** The answer of the change is the finding as it is now, so it is not read (and audited) again. */
  const show = (next: SecurityFindingDetail) => {
    queryClient.setQueryData(securityFindingKey(f.id), next);
    refreshLists();
  };
  const reload = () => {
    void queryClient.invalidateQueries({ queryKey: securityFindingKey(f.id) });
    refreshLists();
  };
  const actions = useRef<HTMLDivElement>(null);
  const setStatus = useMutation({
    mutationFn: (status: "open" | "acknowledged" | "resolved") => setSecurityFindingStatus({ ids: [f.id], status }),
    onSuccess: () => {
      // The button that had the focus may be gone with the next answer, and a keyboard would start over at the top of the page.
      actions.current?.focus();
      reload();
    },
  });
  const assign = useMutation({ mutationFn: (userId: string) => assignSecurityFinding(f.id, userId), onSuccess: show });
  const addNote = useMutation({
    mutationFn: (text: string) => addSecurityFindingNote(f.id, text),
    onSuccess: (next) => {
      setNote("");
      show(next);
    },
  });
  const revoke = useMutation({ mutationFn: (exceptionId: string) => revokeSecurityException(exceptionId), onSuccess: reload });

  // Only what a rule of openlog found: a scanner can call its rules what it likes.
  const text = f.source === "rules" ? ruleText(f.rule_id, locale) : undefined;
  const can = allowedActions(f.status);
  const busy = setStatus.isPending || revoke.isPending;
  const knownAssignee = !f.assignee_user_id || (members.data ?? []).some((m) => m.user_id === f.assignee_user_id);

  return (
    <div className="flex flex-col gap-4" data-testid="security-finding">
      <div className="flex flex-col gap-2">
        <h2 className="text-lg font-semibold [overflow-wrap:anywhere]">{findingTitle(f, locale)}</h2>
        <div className="flex flex-wrap items-center gap-2">
          <SecuritySeverityBadge severity={f.severity} />
          <FindingStatusBadge status={f.status} />
          <span className="inline-flex flex-wrap items-center gap-1.5 text-sm">
            <span className="text-muted-foreground">{t("security.columns.due")}:</span>
            <DueText dueAt={f.due_at} overdue={f.overdue} />
          </span>
          <DeploymentLabel deployments={f.deployments} />
        </div>
        {f.attack_id && (
          <p className="text-sm" data-testid="finding-attack">
            {t("security.attacks.partOf")}{" "}
            <a href={`/security/attacks/${encodeURIComponent(f.attack_id)}`} className="text-primary underline underline-offset-2" onClick={(e) => openInApp(e, () => onOpenAttack(f.attack_id!))}>
              {t("security.attacks.openAttack")}
            </a>
          </p>
        )}
        {(f.deployments ?? []).length > 0 && (
          <p className="text-sm text-muted-foreground" data-testid="finding-deployments">
            {(f.deployments ?? []).map(deploymentText).join(", ")} · {t("security.deployment.hint")}
          </p>
        )}
      </div>

      <WriteGuard block>
        <div ref={actions} tabIndex={-1} role="group" aria-label={t("security.actions.label")} className="flex outline-none flex-wrap items-center gap-2">
          {can.acknowledge && (
            <Button type="button" size="sm" disabled={busy} onClick={() => setStatus.mutate("acknowledged")}>
              {t("security.actions.acknowledge")}
            </Button>
          )}
          {can.resolve && (
            <Button type="button" size="sm" variant="outline" disabled={busy} onClick={() => setStatus.mutate("resolved")}>
              {t("security.actions.resolve")}
            </Button>
          )}
          {can.reopen && (
            <Button type="button" size="sm" variant="outline" disabled={busy} onClick={() => setStatus.mutate("open")}>
              {t("security.actions.reopen")}
            </Button>
          )}
          {can.accept && (
            <Button type="button" size="sm" variant={accepting ? "secondary" : "outline"} aria-expanded={accepting} disabled={busy} onClick={() => setAccepting((v) => !v)}>
              {f.exception ? t("security.actions.changeException") : t("security.actions.accept")}
            </Button>
          )}
          {can.accept && f.allow_kind !== undefined && ( // the field came together with the exceptions by pattern
            <Button type="button" size="sm" variant={everywhere ? "secondary" : "outline"} aria-expanded={everywhere} disabled={busy} onClick={() => setEverywhere((v) => !v)}>
              {t("security.patterns.fromFinding")}
            </Button>
          )}
          {(f.expectable || f.allow_kind) && f.status !== "resolved" && (
            <Button type="button" size="sm" variant={expecting ? "secondary" : "outline"} aria-expanded={expecting} disabled={busy} onClick={() => setExpecting((v) => !v)}>
              {t("security.learning.thisIsExpected")}
            </Button>
          )}
          {addresses.length > 0 && (
            <Button type="button" size="sm" variant={blocking ? "secondary" : "outline"} aria-expanded={blocking} onClick={() => setBlocking((v) => !v)}>
              {t("security.blocking.blockAddress")}
            </Button>
          )}
          <div className="flex min-w-0 items-center gap-2">
            <Label htmlFor={`${uid}-assignee`} className="text-xs text-muted-foreground">
              {t("security.columns.assignee")}
            </Label>
            <NativeSelect id={`${uid}-assignee`} className="h-8 max-w-56 min-w-0" value={f.assignee_user_id} disabled={!members.isSuccess || assign.isPending} onChange={(e) => assign.mutate(e.target.value)}>
              <option value="">{t("security.detail.unassigned")}</option>
              {!knownAssignee && <option value={f.assignee_user_id}>{f.assignee_email || f.assignee_user_id}</option>}
              {(members.data ?? []).map((m) => (
                <option key={m.user_id} value={m.user_id}>
                  {m.name ? `${m.name} (${m.email})` : m.email}
                </option>
              ))}
            </NativeSelect>
          </div>
        </div>
      </WriteGuard>
      <FormError error={setStatus.error ?? assign.error ?? revoke.error ?? members.error} />
      {setStatus.isSuccess && setStatus.data.length === 0 && (
        <p role="status" className="text-sm">
          {t("security.detail.notChanged")}
        </p>
      )}
      {closed > 1 && (
        <p role="status" className="text-sm">
          {t("security.learning.closed", { count: closed })}
        </p>
      )}
      {expecting && f.expectable && (
        <WriteGuard block>
          <ExpectedForm
            start={f.expectable}
            findingId={f.id}
            onCancel={() => setExpecting(false)}
            onDone={(n) => {
              setExpecting(false);
              setClosed(n);
              reload();
            }}
          />
        </WriteGuard>
      )}
      {expecting && f.allow_kind && (
        <WriteGuard block>
          <AllowForm
            finding={f}
            onCancel={() => setExpecting(false)}
            onDone={(n) => {
              setExpecting(false);
              setClosed(n);
              reload();
            }}
          />
        </WriteGuard>
      )}
      {everywhere && (
        <WriteGuard block>
          <PatternForm
            start={{ rule_id: f.rule_id, host_id: "", item: f.item }}
            onCancel={() => setEverywhere(false)}
            onDone={() => {
              setEverywhere(false);
              reload();
            }}
          />
        </WriteGuard>
      )}
      {blocking && (
        <WriteGuard block>
          <BlockForm addresses={addresses} address={block} findingId={f.id} reason={findingTitle(f, locale).slice(0, 500)} onDone={() => setBlocking(false)} onCancel={() => setBlocking(false)} />
        </WriteGuard>
      )}
      {accepting && can.accept && (
        <AcceptRiskForm
          maxDays={f.max_exception_days}
          findingId={f.id}
          members={members.data ?? []}
          onCancel={() => setAccepting(false)}
          onDone={() => {
            setAccepting(false);
            reload();
          }}
        />
      )}

      {f.exception && (
        <Section title={t("security.detail.exception")}>
          <OutsideText>{f.exception.reason}</OutsideText>
          <dl className="grid gap-3 sm:grid-cols-3">
            <Fact label={t("security.accept.owner")}>{f.exception.owner_email || t("security.exceptions.deletedOwner")}</Fact>
            <Fact label={t("security.accept.expires")}>
              <DateTimeText value={f.exception.expires_at} />
            </Fact>
            <Fact label={t("security.exceptions.created")}>
              <DateTimeText value={f.exception.created_at} />
            </Fact>
          </dl>
          <div>
            <WriteGuard>
              <ConfirmAction label={t("security.exceptions.revoke")} confirmLabel={t("security.exceptions.confirmRevoke")} destructive pending={revoke.isPending} onConfirm={() => revoke.mutate(f.exception!.id)} />
            </WriteGuard>
          </div>
        </Section>
      )}

      {f.source === "rules" && f.rule_id === "openlog.host-no-system-log" && f.status !== "resolved" && (
        <Section title={t("security.systemLog.title")}>
          <SystemLogHint />
        </Section>
      )}

      <ReviewSection finding={f} />

      <FindingContext context={f.context} />
      <FindingAddresses addresses={f.addresses} onOpenHost={onOpenHost} />
      {f.subject.type === "host" && f.source === "rules" && <HostEvidence findingId={f.id} />}

      <Section title={t("security.detail.about")}>
        {f.description && <OutsideText>{text?.description ?? f.description}</OutsideText>}
        <dl className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <Fact label={t("security.columns.subject")}>
            {f.subject.type === "host" ? (
              <button type="button" className="inline-flex items-center gap-1 text-left text-primary underline underline-offset-2" onClick={() => onOpenHost(f.subject.id)}>
                <Server className="size-3.5 shrink-0" aria-hidden="true" />
                {subjectText(f.subject)}
              </button>
            ) : (
              subjectText(f.subject)
            )}
          </Fact>
          {f.subject.type === "host" && (
            <Fact label={t("security.detail.hostVerified")}>
              {f.host_verified === null ? t("security.detail.notChecked") : f.host_verified ? t("security.detail.verified") : t("security.detail.notVerified")}
            </Fact>
          )}
          {f.item && <Fact label={t("security.detail.item")}>{f.item}</Fact>}
          <Fact label={t("security.findings.kind")}>{t(`security.kind.${f.kind}`)}</Fact>
          <Fact label={t("security.findings.source")}>{f.source === "rules" ? t("security.findings.sourceRules") : f.source === "openlog-checks" ? t("security.tabs.checks") : f.source}</Fact>
          <Fact label={t("security.detail.rule")}>
            <span className="font-mono text-xs">{f.rule_id}</span>
          </Fact>
          {f.scope && <Fact label={t("security.scans.scope")}>{f.scope}</Fact>}
          <Fact label={t("security.columns.firstSeen")}>
            <DateTimeText value={f.first_seen_at} />
          </Fact>
          <Fact label={t("security.columns.lastSeen")}>
            <DateTimeText value={f.last_seen_at} />
          </Fact>
          <Fact label={t("security.detail.occurrences")}>{`${formatNumber(f.occurrences, locale)}${f.kind === "event" && f.occurrences >= MAX_EVENT_OCCURRENCES ? "+" : ""}`}</Fact>
          {f.reopen_count > 0 && <Fact label={t("security.detail.reopened")}>{formatNumber(f.reopen_count, locale)}</Fact>}
          {f.acknowledged_at && (
            <Fact label={t("security.status.acknowledged")}>
              <DateTimeText value={f.acknowledged_at} /> {f.acknowledged_by_email}
            </Fact>
          )}
          {f.resolved_at && (
            <Fact label={t("security.status.resolved")}>
              <DateTimeText value={f.resolved_at} /> {f.resolve_reason === "fixed" ? t("security.detail.fixed") : f.resolved_by_email}
            </Fact>
          )}
        </dl>
      </Section>

      {f.remediation && (
        <Section title={t("security.detail.remediation")}>
          <OutsideText>{text?.remediation ?? f.remediation}</OutsideText>
        </Section>
      )}

      <Section title={t("security.detail.evidence")} description={t("security.detail.evidenceHint")}>
        {f.evidence.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t("security.detail.noEvidence")}</p>
        ) : (
          <ol className="flex flex-col gap-3">
            {f.evidence.map((e, i) => (
              <li key={i} className="flex min-w-0 flex-col gap-1" data-testid="evidence">
                <span className="text-xs text-muted-foreground">
                  <DateTimeText value={e.at} />
                </span>
                <pre className="rounded-md bg-muted p-2 font-mono text-xs whitespace-pre-wrap [overflow-wrap:anywhere]">{e.text}</pre>
                {Object.keys(e.attributes).length > 0 && (
                  <dl className="flex flex-wrap gap-x-4 gap-y-1 font-mono text-xs">
                    {Object.entries(e.attributes).map(([k, v]) => (
                      <div key={k} className="min-w-0 [overflow-wrap:anywhere]">
                        <dt className="inline text-muted-foreground">{k}=</dt>
                        <dd className="inline">{v}</dd>
                      </div>
                    ))}
                  </dl>
                )}
              </li>
            ))}
          </ol>
        )}
      </Section>

      <SourceNotice notice={f.notice} />
      <FindingTimeline id={f.id} onOpenTrace={onOpenTrace} onOpenFinding={onOpenFinding} />

      {f.references.length > 0 && (
        <Section title={t("security.detail.references")}>
          <ReferenceList references={f.references} />
        </Section>
      )}

      <Section title={t("security.detail.history")}>
        <WriteGuard block>
          <form
            className="flex flex-col gap-2"
            onSubmit={(e) => {
              e.preventDefault();
              if (note.trim()) addNote.mutate(note.trim());
            }}
          >
            <Label htmlFor={`${uid}-note`}>{t("security.detail.note")}</Label>
            <textarea id={`${uid}-note`} rows={2} maxLength={4000} className="rounded-md border border-input bg-background px-3 py-2 text-sm shadow-xs" value={note} onChange={(e) => setNote(e.target.value)} />
            <div className="flex flex-wrap items-center gap-2">
              <Button type="submit" size="sm" variant="outline" disabled={addNote.isPending || !note.trim()}>
                {t("security.detail.addNote")}
              </Button>
              <FormError error={addNote.error} />
            </div>
          </form>
        </WriteGuard>
        <ol className="flex flex-col gap-3">
          {f.history.map((h, i) => (
            <HistoryEntry key={`${h.at}-${i}`} entry={h} />
          ))}
        </ol>
      </Section>
    </div>
  );
}
