// The commands that a person runs in the container of openlog-reviewer (docs/operations/security-review.md, D-184). openlog has no sign-in for the
// tool: these start the tool's own one in the person's terminal. They are pasted into a root shell, so the name of the container, which the
// reviewer reports itself, is used only when it is nothing but a container id or the name of a pod.

export type ReviewerAction = "sign-in" | "status" | "update";

/** Null when the reviewer has a name that says nothing about its container. */
export function reviewerCommand(instance: string, action: ReviewerAction): string | null {
  if (/^[0-9a-f]{12}$/.test(instance)) return `sudo docker exec -it ${instance} openlog-reviewer ${action}`;
  if (/^[a-z0-9]([a-z0-9-]{0,80}[a-z0-9])?-[a-z0-9]{8,10}-[a-z0-9]{5}$/.test(instance)) return `kubectl exec -it ${instance} -- openlog-reviewer ${action}`;
  return null;
}
