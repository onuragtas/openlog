# Host identity

Anybody who has a license key can send data for any of your hosts, unless openlog can tell the machines apart. Since this release every
infra agent creates a key on its first start and signs what it sends. openlog remembers the first key it sees for a host and notices
everything that does not match. You decide when to start refusing it.

How it works, and what it does not protect against, is in [the contract](../contracts/host-identity.md).

## Turn it on

1. **Upgrade the backend, then the agents.** Nothing changes for your data: the mode is **Observe**.
2. **Open Fleet → Host identity.** *With a key* counts the hosts that sign. *Without a key* counts agents that do not: older versions, or
   `host.identity: off`.
3. **Look at *Failed checks* for a few days.** The usual causes are in the table below.
4. **Change the mode to Enforce.** Host metrics, inventory and logs of a host with a key are then accepted only with its signature. Traces and
   the metrics and logs of your applications are not affected.

If something you need is refused, change the mode back. Ingest follows within 30 seconds.

## A key is waiting

Another key signed for a host that already has one. It is a reinstalled machine, a clone, or somebody else. Compare before you approve:

```sh
sudo openlog-infra-agent -identity
```

When the fingerprint on the machine is the one in openlog, approve it. When you cannot find a machine with that fingerprint, reject it and
[replace the license key](../contracts/api.md): somebody else has it.

Until then the agent keeps its data in the disk buffer and delivers it after the approval.

## Approve a host before it gets passwords

Passwords of integrations that you enter in openlog are sent only to hosts that you approved. A host that is new since this rule shows
"Settings with a password are not sent to this host yet" where you configure the integration.

1. Open the host, **Overview → Host identity → Key details**. The card is there while something needs a decision; otherwise a badge next to the name of the host says how it stands.
2. Run `sudo openlog-infra-agent -identity` on the machine and compare the fingerprint.
3. Choose **Approve host**. The passwords arrive with one of the next syncs.

**Fleet → Host identity → Get no passwords yet** lists all of them. Hosts that openlog knew before the upgrade count as approved: look through the
list once and forget hosts you do not recognize. Settings without a password need no approval.

Agents that do not sign (older versions, `host.identity: off`) get no password either. They keep the one they already have.

## Failed checks

| openlog says | Usual cause | What to do |
|---|---|---|
| Host data without a signature | An OpenTelemetry Collector on the same machine, or an agent that went back to an older version | Remove `system.*` metrics or `host.id` from the collector, or forget the host |
| Signed with another key | See above | Compare the fingerprint |
| The host's clock is more than 5 minutes off | NTP is not running | Fix the clock; the agent then delivers what it kept |
| Signature does not match the request | A proxy between the agent and openlog changes the body | Let it pass the body through. Removing or redoing the compression is fine |
| Request received twice | A proxy that sends requests again | Turn retries of `POST` requests off |

## Images and clones

Before you turn a machine into an image, stop the agent and remove its identity. A copy that has both the machine id and the key is
indistinguishable from the original.

```sh
sudo systemctl stop openlog-infra-agent
sudo rm -rf /var/lib/openlog-infra-agent/identity /var/lib/openlog-infra-agent/buffer
sudo truncate -s 0 /etc/machine-id
```

## Containers and Kubernetes

The key lives in the agent's `state_dir`. The Helm chart keeps it on the node (`node.stateHostPath`), so pods can be replaced freely. An
agent container without a volume there creates a new key every time and needs an approval every time: mount one, or set this in its
configuration:

```yaml
host:
  identity: off
```

## A machine is gone

**Forget host** removes its key. Do the same when you go back to an agent version that does not sign.
