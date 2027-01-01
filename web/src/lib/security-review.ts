import { securitySeverityVariant } from "./security";

/** The colour of a verdict. A harmless one is not green: it is an opinion, and green reads as settled. */
export function verdictVariant(verdict: string): ReturnType<typeof securitySeverityVariant> {
  if (verdict === "attack") return "destructive";
  if (verdict === "suspicious") return "warning";
  return "outline";
}
