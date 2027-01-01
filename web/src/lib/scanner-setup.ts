// The commands that set up openlog-scanner (docs/operations/scanner.md, D-170). They are pasted into a root shell, so they hold nothing that
// a shell could read differently: fixed text, a code of hex digits and an address of harmless characters, without quotes.

const RELEASES = "https://github.com/onuragtas/openlog/releases";

/** The installer of the running version, which knows what this server can do; the newest one for a build that is no release. */
export function installerUrl(version?: string): string {
  return version && /^\d+\.\d+\.\d+(-(alpha|beta|rc)[0-9A-Za-z.]*)?$/.test(version) ? `${RELEASES}/download/v${version}/install-server.sh` : `${RELEASES}/latest/download/install-server.sh`;
}

export interface ScannerCommand {
  version?: string;
  /** Without a code the command updates the scanner that is there. */
  code?: string;
  /** Address of openlog, for a machine that does not run it. */
  apiUrl?: string;
  openvas?: boolean;
}

/** Null when a part is not what it has to be: then there is nothing safe to paste. */
export function scannerCommand({ version, code, apiUrl, openvas }: ScannerCommand): string | null {
  if (code !== undefined && !/^ole_[0-9a-f]{48}$/.test(code)) return null;
  if (apiUrl !== undefined && !/^https?:\/\/[A-Za-z0-9.-]+(:\d+)?$/.test(apiUrl)) return null;
  const args = [code ? `--scanner-code ${code}` : "--scanner", ...(apiUrl ? [`--api-url ${apiUrl}`] : []), ...(openvas ? ["--openvas"] : [])];
  return `curl -fsSL ${installerUrl(version)} | sudo sh -s -- ${args.join(" ")}`;
}

/** An address that means another machine when it is used from there. */
export function isLoopback(url: string): boolean {
  try {
    const host = new URL(url).hostname;
    return host === "localhost" || host.endsWith(".localhost") || host === "[::1]" || /^127\./.test(host);
  } catch {
    return false;
  }
}
