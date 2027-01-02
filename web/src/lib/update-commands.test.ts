import { describe, expect, it } from "vitest";
import { noticeCommand } from "./update-commands";

// mobile/test/update_commands_test.dart has the same cases.
describe("noticeCommand", () => {
  const url = "https://github.com/onuragtas/openlog/releases/latest/download/install-server.sh";
  it("re-runs the installer where it was used", () => {
    expect(noticeCommand("compose_changes_pending", { directory: "/opt/openlog-server", project: "openlog" })).toEqual({ kind: "installer", command: `curl -fsSL ${url} | sudo sh`, directoryUnknown: false });
    expect(noticeCommand("compose_apply_failed", { directory: "/srv/apm" })?.command).toBe(`curl -fsSL ${url} | sudo sh -s -- --dir /srv/apm`);
    expect(noticeCommand("compose_outdated_bundle", { directory: "/srv/apm", project: "apm" })?.command).toBe(`curl -fsSL ${url} | sudo sh -s -- --dir /srv/apm --project apm`);
    expect(noticeCommand("updater_outdated_bundle", {})?.directoryUnknown).toBe(true); // an older updater does not say
  });
  it("uses docker compose for files that a person keeps", () => {
    expect(noticeCommand("compose_outdated", { directory: "/srv/openlog/deploy/compose", running_version: "1.2.3" })?.command).toBe("cd /srv/openlog/deploy/compose && git fetch --tags && git checkout v1.2.3 && docker compose up -d");
    expect(noticeCommand("updater_outdated")?.command).toBe("docker compose --profile updater up -d openlog-updater");
  });
  it("never puts anything into a command that a shell reads differently", () => {
    expect(noticeCommand("compose_changes_pending", { directory: "/srv/x; rm -rf /", project: "$(id)" })?.command).toBe(`curl -fsSL ${url} | sudo sh`);
    expect(noticeCommand("compose_outdated", { running_version: "1.2.3; id" })).toBeNull();
  });
  it("has none where one command is not enough", () => {
    expect(noticeCommand("updater_outdated_kubernetes", { running_version: "1.2.3" })).toBeNull();
  });
});
