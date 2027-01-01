// Security screens (/security/…): findings of the log rules and of external scanners, accepted risks, security sensors
// and their outbound allowlist, rules and settings (docs/contracts/security.md, D-161; docs/contracts/security-sensor.md, D-163). Notifications link to /security/findings/<id>.
import { getRouteApi, Link, Outlet, useLocation, useNavigate, useRouter } from "@tanstack/react-router";
import { ArrowLeft, Lock } from "lucide-react";
import { useTranslation } from "react-i18next";
import { useMe } from "@/api/account";
import { can } from "@/api/roles";
import { PageHeader } from "@/components/AppShell";
import { ReadOnlyNotice } from "@/components/ReadOnly";
import { AddressSettings } from "@/components/security/AddressSettings";
import { ExposureSettings } from "@/components/security/ExposureSettings";
import { InboundSettings } from "@/components/security/InboundSettings";
import { AttackDetail, AttacksList } from "@/components/security/Attacks";
import { ComplianceView } from "@/components/security/ComplianceView";
import { DmarcDomainPage, DmarcPage } from "@/components/security/DmarcPage";
import { BlocksList } from "@/components/security/BlocksList";
import { CustomChecks } from "@/components/security/CustomChecks";
import { ExceptionsList } from "@/components/security/ExceptionsList";
import { FindingDetail } from "@/components/security/FindingDetail";
import { FirewallSettings } from "@/components/security/FirewallSettings";
import { FindingSettings } from "@/components/security/FindingSettings";
import { FindingsList } from "@/components/security/FindingsList";
import { CoveragePage } from "@/components/security/CoveragePage";
import { ExceptionPatterns } from "@/components/security/ExceptionPatterns";
import { ImportSection } from "@/components/security/ImportSection";
import { SecurityLogPage } from "@/components/security/SecurityLogPage";
import { LearningPage } from "@/components/security/LearningPage";
import { LearningNotice } from "@/components/security/LearningStatus";
import { OriginPage } from "@/components/security/OriginPage";
import { OutboundAllowlist } from "@/components/security/OutboundAllowlist";
import { Questions } from "@/components/security/Questions";
import { ReviewNotes } from "@/components/security/ReviewNotes";
import { ReviewSettings } from "@/components/security/ReviewSettings";
import { RulesManager } from "@/components/security/RulesManager";
import { ScannerPanel } from "@/components/security/ScannerPanel";
import { ScansTable } from "@/components/security/ScansTable";
import { SensorsList } from "@/components/security/SensorsList";
import { TelegramLinks } from "@/components/security/TelegramLinks";
import { EmptyState, LoadingState } from "@/components/StateViews";
import type { FindingsSearch } from "@/lib/security";

const findingsRoute = getRouteApi("/app/security/findings");
const findingRoute = getRouteApi("/app/security/findings/$id");
const attacksRoute = getRouteApi("/app/security/attacks");
const attackRoute = getRouteApi("/app/security/attacks/$id");
const exceptionsRoute = getRouteApi("/app/security/exceptions");
const dmarcRoute = getRouteApi("/app/security/dmarc/$domain");
const blocksRoute = getRouteApi("/app/security/blocks");
const coverageRoute = getRouteApi("/app/security/coverage");
const learningRoute = getRouteApi("/app/security/learning");
const sensorsRoute = getRouteApi("/app/security/sensors");

const TABS = [
  { to: "/security/findings", label: "security.tabs.findings" },
  { to: "/security/coverage", label: "security.tabs.coverage" },
  { to: "/security/exceptions", label: "security.tabs.exceptions" },
  { to: "/security/blocks", label: "security.tabs.blocks" },
  { to: "/security/sensors", label: "security.tabs.sensors" },
  { to: "/security/outbound", label: "security.tabs.outbound" },
  { to: "/security/origin", label: "security.tabs.origin" },
  { to: "/security/dmarc", label: "security.tabs.dmarc" },
  { to: "/security/learning", label: "security.tabs.learning" },
  { to: "/security/log", label: "security.tabs.log" },
  { to: "/security/rules", label: "security.tabs.rules" },
  { to: "/security/checks", label: "security.tabs.checks" },
  { to: "/security/scanner", label: "security.tabs.scanner" },
  { to: "/security/compliance", label: "security.tabs.compliance" },
  { to: "/security/settings", label: "security.tabs.settings" },
] as const;

export function SecurityLayout() {
  const { t } = useTranslation();
  const me = useMe();
  // Attacks are another view of the findings.
  const onAttacks = useLocation({ select: (l) => l.pathname.startsWith("/security/attacks") });
  if (me.isPending) return <LoadingState />;
  // Nothing below is mounted for anybody else, so nothing is asked that the server would refuse.
  const allowed = can(me.data?.role, "security.read");
  return (
    <div className="flex flex-col gap-4">
      <PageHeader title={t("security.title")} subtitle={t("security.subtitle")} />
      {!allowed ? (
        <EmptyState icon={<Lock className="size-5" aria-hidden="true" />}>
          <p className="font-medium text-foreground">{t("security.needsAdmin")}</p>
          <p className="mt-1">{t("security.needsAdminHint")}</p>
        </EmptyState>
      ) : (
        <>
          <nav aria-label={t("security.tabs.sections")} className="-mt-2 flex gap-1 overflow-x-auto border-b [scrollbar-width:none]">
            {TABS.map((tab) => (
              <Link
                key={tab.to}
                to={tab.to}
                {...(onAttacks && tab.to === "/security/findings" ? { "data-status": "active" } : {})}
                className="-mb-px border-b-2 border-transparent px-3 py-2 text-sm whitespace-nowrap pointer-coarse:py-2.5 text-muted-foreground hover:text-foreground data-[status=active]:border-primary data-[status=active]:font-medium data-[status=active]:text-foreground"
              >
                {t(tab.label)}
              </Link>
            ))}
          </nav>
          <ReadOnlyNotice />
          <Outlet />
        </>
      )}
    </div>
  );
}

/** Findings one by one, or as attacks. */
function FindingsNav() {
  const { t } = useTranslation();
  const link = "rounded-md border px-3 py-1.5 text-sm text-muted-foreground hover:text-foreground data-[status=active]:border-primary data-[status=active]:font-medium data-[status=active]:text-foreground";
  return (
    <nav aria-label={t("security.attacks.view")} className="flex gap-2">
      <Link to="/security/findings" className={link}>
        {t("security.attacks.single")}
      </Link>
      <Link to="/security/attacks" className={link}>
        {t("security.attacks.title")}
      </Link>
    </nav>
  );
}

export function SecurityAttacksPage() {
  const { status } = attacksRoute.useSearch();
  const navigate = useNavigate({ from: "/security/attacks" });
  return (
    <div className="flex flex-col gap-3">
      <FindingsNav />
      <AttacksList
        status={status ?? "active"}
        onStatus={(s) => void navigate({ search: (prev) => ({ ...prev, status: s === "active" ? undefined : s }), replace: true })}
        onOpen={(id) => void navigate({ to: "/security/attacks/$id", params: { id } })}
      />
    </div>
  );
}

export function SecurityAttackPage() {
  const { t } = useTranslation();
  const { id } = attackRoute.useParams();
  const navigate = useNavigate();
  return (
    <div className="flex flex-col gap-3">
      <Link to="/security/attacks" className="inline-flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
        <ArrowLeft className="size-4" aria-hidden="true" />
        {t("security.attacks.back")}
      </Link>
      <AttackDetail key={id} id={id} onOpenFinding={(finding) => void navigate({ to: "/security/findings/$id", params: { id: finding } })} />
    </div>
  );
}

export function SecurityFindingsPage() {
  const search = findingsRoute.useSearch();
  const navigate = useNavigate({ from: "/security/findings" });
  return (
    <div className="flex flex-col gap-3">
      <FindingsNav />
      <FindingsList
        search={search}
        notice={(nothingFound) => <LearningNotice nothingFound={nothingFound} />}
        onSearch={(patch: Partial<FindingsSearch>) => void navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })}
        onOpen={(id) => void navigate({ to: "/security/findings/$id", params: { id } })}
      />
    </div>
  );
}

export function SecurityFindingPage() {
  const { t } = useTranslation();
  const { id } = findingRoute.useParams();
  const { block } = findingRoute.useSearch();
  const navigate = useNavigate();
  return (
    <div className="flex flex-col gap-3">
      <Link to="/security/findings" className="inline-flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
        <ArrowLeft className="size-4" aria-hidden="true" />
        {t("security.detail.back")}
      </Link>
      <FindingDetail key={id} id={id} block={block} onOpenHost={(hostId) => void navigate({ to: "/hosts/$hostId", params: { hostId } })} onOpenTrace={(traceId) => void navigate({ to: "/traces/$traceId", params: { traceId } })} onOpenFinding={(other) => void navigate({ to: "/security/findings/$id", params: { id: other } })} onOpenAttack={(attack) => void navigate({ to: "/security/attacks/$id", params: { id: attack } })} />
    </div>
  );
}

export function SecurityLearningPage() {
  const { host } = learningRoute.useSearch();
  const navigate = useNavigate({ from: "/security/learning" });
  return <LearningPage hostId={host ?? ""} onHost={(id) => void navigate({ search: (prev) => ({ ...prev, host: id || undefined }), replace: true })} />;
}

export function SecurityExceptionsPage() {
  const { state } = exceptionsRoute.useSearch();
  const navigate = useNavigate({ from: "/security/exceptions" });
  return (
    <div className="flex flex-col gap-8">
      <ExceptionsList
        state={state ?? "active"}
        onState={(s) => void navigate({ search: (prev) => ({ ...prev, state: s === "ended" ? s : undefined }), replace: true })}
        onOpen={(id) => void navigate({ to: "/security/findings/$id", params: { id } })}
      />
      <ExceptionPatterns state={state ?? "active"} />
    </div>
  );
}

export function SecurityBlocksPage() {
  const { state } = blocksRoute.useSearch();
  const navigate = useNavigate({ from: "/security/blocks" });
  return (
    <BlocksList
      state={state ?? "active"}
      onState={(s) => void navigate({ search: (prev) => ({ ...prev, state: s === "ended" ? s : undefined }), replace: true })}
      onOpen={(id) => void navigate({ to: "/security/findings/$id", params: { id } })}
    />
  );
}

export function SecuritySensorsPage() {
  const { q } = sensorsRoute.useSearch();
  const navigate = useNavigate({ from: "/security/sensors" });
  return <SensorsList search={q ?? ""} onSearch={(next) => void navigate({ search: (prev) => ({ ...prev, q: next || undefined }), replace: true })} />;
}

export function SecurityCoveragePage() {
  const { change } = coverageRoute.useSearch();
  const router = useRouter();
  return <CoveragePage change={change} onOpen={(path) => router.history.push(path)} />;
}

export function SecurityLogRoutePage() {
  return <SecurityLogPage />;
}

export function SecurityOutboundPage() {
  return <OutboundAllowlist />;
}

export function SecurityOriginPage() {
  return <OriginPage />;
}

export function SecurityDmarcPage() {
  return <DmarcPage />;
}

export function SecurityDmarcDomainPage() {
  const { t } = useTranslation();
  const { domain } = dmarcRoute.useParams();
  return (
    <div className="flex flex-col gap-3">
      <Link to="/security/dmarc" className="inline-flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
        <ArrowLeft className="size-4" aria-hidden="true" />
        {t("security.dmarc.back")}
      </Link>
      <DmarcDomainPage key={domain} domain={domain} />
    </div>
  );
}

export function SecurityRulesPage() {
  return (
    <div className="flex flex-col gap-4">
      <RulesManager />
      <ScansTable />
    </div>
  );
}

export function SecuritySettingsPage() {
  return (
    <div className="flex flex-col gap-8">
      <FindingSettings />
      <ReviewSettings />
      <ReviewNotes />
      <Questions />
      <FirewallSettings />
      <ExposureSettings />
      <InboundSettings />
      <AddressSettings />
      <TelegramLinks />
      <ImportSection />
    </div>
  );
}

export function SecurityChecksPage() {
  return <CustomChecks />;
}

export function SecurityScannerPage() {
  return <ScannerPanel />;
}

export function SecurityCompliancePage() {
  return <ComplianceView />;
}
