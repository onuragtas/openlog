// The command that settles a notice of openlog-updater (Settings -> Version). It is pasted into a shell on the server, so what comes from the server's
// own status document goes in only when it cannot be read as anything but a name.
import { installerUrl } from "@/lib/scanner-setup";

/** Where install-server.sh installs without --dir, and the project it uses without --project. */
const DEFAULT_DIR = "/opt/openlog-server";
const DEFAULT_PROJECT = "openlog";

export interface NoticeCommand {
  /** installer: re-run install-server.sh; compose: docker compose in the directory of the files. */
  kind: "installer" | "compose";
  command: string;
  /** The directory is not known, so the person has to be in it or add --dir. */
  directoryUnknown: boolean;
}

/** Null where there is no single command, as for Kubernetes. */
export function noticeCommand(code: string, params: Record<string, string> = {}): NoticeCommand | null {
  const dir = /^\/[A-Za-z0-9._/-]+$/.test(params.directory ?? "") ? params.directory! : "";
  const project = /^[a-z0-9][a-z0-9_-]*$/.test(params.project ?? "") ? params.project! : "";
  const version = /^\d+\.\d+\.\d+[0-9A-Za-z.+-]*$/.test(params.running_version ?? "") ? params.running_version! : "";
  switch (code) {
    case "compose_outdated_bundle":
    case "compose_changes_pending":
    case "compose_apply_failed":
    case "updater_outdated_bundle": {
      const args = [...(dir && dir !== DEFAULT_DIR ? [`--dir ${dir}`] : []), ...(project && project !== DEFAULT_PROJECT ? [`--project ${project}`] : [])];
      return { kind: "installer", command: `curl -fsSL ${installerUrl()} | sudo sh${args.length ? ` -s -- ${args.join(" ")}` : ""}`, directoryUnknown: !dir };
    }
    case "compose_outdated":
      if (!version) return null;
      return { kind: "compose", command: `${dir ? `cd ${dir} && ` : ""}git fetch --tags && git checkout v${version} && docker compose up -d`, directoryUnknown: !dir };
    case "updater_outdated":
      return { kind: "compose", command: `${dir ? `cd ${dir} && ` : ""}docker compose --profile updater up -d openlog-updater`, directoryUnknown: !dir };
  }
  return null;
}
