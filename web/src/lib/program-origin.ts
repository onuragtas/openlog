// What the consoles know about the origin of programs (docs/contracts/program-origin.md). mobile/lib/src/program_origin.dart says the same.
import type { Origin, OriginProgram } from "@/api/security-origin";

/** Order of the filter, what is wrong first. */
export const VERDICTS = ["changed", "unknown", "waiting", "unchecked", "match", "outside"] as const;
export type Verdict = (typeof VERDICTS)[number];

export const verdictVariant = (v: string) => (v === "changed" || v === "unknown" ? "destructive" : v === "match" ? "success" : v === "waiting" ? "warning" : "muted");

/** What is a finding when findings are on, and would be one in the preview. */
export const wrongCount = (o: Pick<Origin, "verdicts">) => (o.verdicts.unknown ?? 0) + (o.verdicts.changed ?? 0);

/** job #build (commit) */
export function buildLabel(b: NonNullable<OriginProgram["build"]>): string {
  return `${b.job} #${b.build}${b.commit ? ` (${b.commit.slice(0, 12)})` : ""}`;
}

/** One entry per line or comma, without blanks. */
export const lines = (text: string) => [...new Set(text.split(/[\n,]/).map((s) => s.trim()).filter(Boolean))];

export const CI_SYSTEMS = ["github", "gitlab", "jenkins"] as const;
export type CiSystem = (typeof CI_SYSTEMS)[number];
export const BUILD_KINDS = ["files", "image"] as const;
export type BuildKind = (typeof BUILD_KINDS)[number];

const VARIABLES: Record<CiSystem, { job: string; build: string; commit: string }> = {
  github: { job: "$GITHUB_REPOSITORY", build: "$GITHUB_RUN_NUMBER", commit: "$GITHUB_SHA" },
  gitlab: { job: "$CI_PROJECT_PATH", build: "$CI_PIPELINE_IID", commit: "$CI_COMMIT_SHA" },
  jenkins: { job: "$JOB_NAME", build: "$BUILD_NUMBER", commit: "$GIT_COMMIT" },
};

// Without a backslash: YAML, a shell and a Groovy string each have their own idea of what one means.
function commands(ci: CiSystem, kind: BuildKind, url: string): string[] {
  const v = VARIABLES[ci];
  const list =
    kind === "files"
      ? [`list=$(for f in dist/*; do printf '{"path":"%s","sha256":"%s"},' "$f" "$(sha256sum "$f" | cut -d ' ' -f 1)"; done)`]
      : [`digest=$(docker inspect --format '{{index .RepoDigests 0}}' "$IMAGE" | cut -d @ -f 2)`, `list=$(printf '{"image":"%s","digest":"%s"},' "$IMAGE" "$digest")`];
  return [
    ...list,
    `printf '{"job":"%s","build":"%s","commit":"%s","artifacts":[%s]}' "${v.job}" "${v.build}" "${v.commit}" "\${list%,}" |`,
    `  curl -fsS "${url}/api/v1/security/builds" -H "Authorization: Bearer $OPENLOG_BUILD_KEY" -H 'Content-Type: application/json' --data-binary @-`,
  ];
}

const indent = (by: number, list: readonly string[]) => list.map((l) => " ".repeat(by) + l).join("\n");

/** The step that tells openlog what a pipeline built. docs/guide/program-origin.md has the same text. */
export function buildStep(ci: CiSystem, kind: BuildKind, url: string): string {
  const c = commands(ci, kind, url);
  switch (ci) {
    case "github":
      return `- name: Tell openlog what was built\n  env:\n    OPENLOG_BUILD_KEY: \${{ secrets.OPENLOG_BUILD_KEY }}\n  run: |\n${indent(4, c)}`;
    case "gitlab":
      return `report-build:\n  stage: deploy\n  script:\n    - |\n${indent(6, c)}`;
    case "jenkins":
      return `stage('Tell openlog what was built') {\n  steps {\n    withCredentials([string(credentialsId: 'openlog-build-key', variable: 'OPENLOG_BUILD_KEY')]) {\n      sh '''\n${indent(8, c)}\n      '''\n    }\n  }\n}`;
  }
}
