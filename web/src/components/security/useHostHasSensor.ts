import { useQuery } from "@tanstack/react-query";
import { useMe } from "@/api/account";
import { ApiError } from "@/api/client";
import { can } from "@/api/roles";
import { securitySensorQuery } from "@/api/security";

/** Whether the host screen has a Security tab: for people who may see it, on a host with a sensor. A 404 is a host without one. */
export function useHostHasSensor(hostId: string, asked: boolean): boolean {
  const me = useMe();
  const allowed = can(me.data?.role, "security.read");
  const q = useQuery({ ...securitySensorQuery(hostId), enabled: allowed });
  if (!allowed) return false;
  // A link straight to the tab keeps it while the answer is on its way.
  if (q.isPending) return asked;
  return !(q.error instanceof ApiError && (q.error.status === 404 || q.error.status === 403));
}
