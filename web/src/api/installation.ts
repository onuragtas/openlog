// Settings of the installation itself (docs/operations/server-health.md, D-168): heartbeat, who is told, backups, updater schedule.
import { queryOptions } from "@tanstack/react-query";
import { api, unwrap } from "./client";
import type { components } from "./schema.gen";

type S = components["schemas"];
export type InstallationSettings = S["InstallationSettings"];
export type InstallationPatch = S["InstallationSettingsPatch"];
export type InstallationSource = S["InstallationSettingSource"];
export type HeartbeatTest = S["InstallationHeartbeatTest"];
export type BackupRequest = S["InstallationBackupRequest"];

/** A backup somebody asked for that openlog-updater has not finished. */
export const backupRunning = (r: BackupRequest | null | undefined): boolean => r?.state === "pending" || r?.state === "running";

export const installationQuery = () =>
  queryOptions({
    queryKey: ["installation", "settings"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/installation/settings", { signal })),
    // The state of a requested backup changes within seconds, everything else once a minute.
    refetchInterval: (q) => (backupRunning(q.state.data?.backup.last_request) ? 3_000 : 60_000),
  });

export async function patchInstallation(body: InstallationPatch): Promise<InstallationSettings> {
  return unwrap(await api.PATCH("/api/v1/installation/settings", { body }));
}

export async function testHeartbeat(): Promise<HeartbeatTest> {
  return unwrap(await api.POST("/api/v1/installation/heartbeat/test", {}));
}

/** Makes a key pair. The server keeps neither of them; the private key is in this answer only. */
export async function createBackupKey(): Promise<S["InstallationBackupKey"]> {
  return unwrap(await api.POST("/api/v1/installation/backup/key", {}));
}

/** Makes a backup and restores it into a throw-away database. */
export async function testBackup(): Promise<BackupRequest> {
  return unwrap(await api.POST("/api/v1/installation/backup/test", {}));
}

export async function runBackup(): Promise<BackupRequest> {
  return unwrap(await api.POST("/api/v1/installation/backup/run", {}));
}
