// The commands that a person runs in the container of openlog-reviewer
// (docs/operations/security-review.md, D-184). They are pasted into a root
// shell, so the name of the container, which the reviewer reports itself, is
// used only when it is nothing but a container id or the name of a pod. The
// web has the same in web/src/lib/reviewer-setup.ts.

final _container = RegExp(r'^[0-9a-f]{12}$');
final _pod = RegExp(
  r'^[a-z0-9]([a-z0-9-]{0,80}[a-z0-9])?-[a-z0-9]{8,10}-[a-z0-9]{5}$',
);

/// Null when the reviewer has a name that says nothing about its container.
/// [action] is sign-in, status or update.
String? reviewerCommand(String instance, String action) {
  if (_container.hasMatch(instance)) {
    return 'sudo docker exec -it $instance openlog-reviewer $action';
  }
  if (_pod.hasMatch(instance)) {
    return 'kubectl exec -it $instance -- openlog-reviewer $action';
  }
  return null;
}
