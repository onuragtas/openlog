# Contract: Machines without an agent (D-179)

openlog shows which machines are on an organization's networks and have no agent. Hosts that have one report the machines they know anyway; the
[scanner](scanner.md) can ask a network that an admin named.

This file is binding for the inventory category `network_neighbor`, the tables `network_discovery`, `network_observers` and `network_machines`
(`migrations/postgres/0150_network_machines.sql`), the scan `discovery` (`0151_network_scan.sql`), and the API `/api/v1/machines`. The code is in `internal/security/machines*.go`,
`internal/scanner/discovery.go` and `agents/infra/internal/inventory/neighbors*.go`.

## 1. What hosts report

The infra agent (Linux) reads two tables of the kernel with every inventory. **It sends nothing to find a machine**, and needs no privilege for it.

| From | What | Not reported |
|---|---|---|
| the neighbour table (ARP and NDP, over netlink; `/proc/net/arp` when the agent runs in a container with a network of its own) | address, hardware address, interface, when the kernel last heard from it | entries that never answered, that a program wrote, or that are older than 24 hours |
| open TCP connections (`/proc/net/tcp`, `tcp6`) | address; the port when this host opened the connection | connections that are not established; on a Kubernetes node everything that is not a neighbour too, because a connection there can name a service, which is no machine |
| the default route | that an address is the gateway | |

Only private addresses (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`), at most 512 per host, the gateway and neighbours first. The host's own addresses and everything behind bridges for its own containers and virtual machines
(`docker0`, `br-<id>`, `veth…`, `virbr…`, `cni…`, `flannel…`, `cali…`) are left out. A bridge with another name, such as `vmbr0` of Proxmox, connects to the real network and counts.

A change in these tables does not cause an inventory of its own, and is not in the host's change history. `inventory.neighbors: false` in the agent's configuration turns the category off. An agent from before this category refuses that
setting, so write it after the update.

**Limits.** A host knows only whom it talks to. A machine that no host with an agent has talked to is not found this way, and macOS and Windows hosts do not report neighbours.

## 2. Which sightings are one machine

`openlog-alert` compares the latest inventories of an organization every 5 minutes.

1. **The same hardware address is one machine**, whatever its address. So a changed DHCP address makes no new entry, and a machine with several addresses is one.
2. Without a hardware address (seen only through a connection, or by a scanner in another network) the address decides. When somebody reports the hardware address later, the entry gets it.
3. **A hardware address that is not one machine's** is not used: those that routers share (VRRP, HSRP), and one with more than 8 IPv4 addresses, which is a router that answers for others.
4. **A machine that has an agent is no entry.** It is recognized by the hardware address of one of its interfaces, or by an address that it reported in the last 24 hours. Another hardware address at the address of a host is another machine, because private
   addresses are used again in the next network; unless that hardware address was seen with other addresses too, which is a router on the way.

What this gets wrong: a phone that makes up a new hardware address each time is a new machine each time. A virtual machine that is reached through the hardware address of a host with an agent counts as that host. Two machines with one address in two networks that are only seen through
connections are one entry.

**An entry closes by itself** when an agent reports its hardware address, or its address where no hardware address is known. It opens again when the machine is seen and no agent has reported for 7 days.
Entries are deleted 90 days after the machine was last seen. At most 5000 per organization.

Everything here is the sender's word, like all host data ([host-identity.md](host-identity.md)): somebody with the license key can invent neighbours.

## 3. Asking a network

Off until an admin adds a target of the kind `network` under **Security → Scanner**. Everything in [scanner.md](scanner.md) applies to it: consent, time window, longest duration, pressure, one scan at a time, and the permission of the operator where the installation is open to others.

- **Which networks:** private IPv4, at most a /22 (1022 addresses) per target, and only when a host of the organization reported an address in it in the last 24 hours. Checked when it is added and every time it is handed out; the scanner checks range and size again.
- **What it does:** opens TCP connections to the ports 22, 80, 135, 443, 445, 631, 3306, 3389, 5432, 6379, 8006, 8080, 8443 and 9100 of each address, no faster than the scanner's requests per second (30 by default: a /22 takes about 8 minutes). Of those that are open it reads the
  greeting of SSH, and the certificate and the title of the start page on web ports. It looks up the name of the address in the DNS of the scanner. **It sends nothing to other ports**, because a printer prints what arrives at 9100. No password, no exploit, no check for holes.
- **Whom it leaves alone:** addresses of hosts that have an agent, cloud metadata services, and itself.
- **What counts as a machine:** an open port, a refused connection, or an entry in the scanner's own neighbour table. When more than 90% of a network (and at least 50 addresses) answer, something on the way answers for all; then the scan is partial, and these are not recorded.
- **Result:** the machines go to `POST /security/scanner/jobs/{id}/machines`, and only addresses of the network of that scan are accepted. Then the run ends like any other. Finding nobody is a complete run.

## 4. What people see and decide

`GET /api/v1/machines`, and **Inventory → Machines without an agent** in both consoles.

**The guess** of the system comes with its reason and with how much it says: `likely` (the SSH greeting names it, a page title names it, ports only Windows or a printer has) or `possible` (OpenSSH that names no system, only port 3389, the default gateway). Without any sign there is no guess. The
hardware address is named only for hypervisors, from a short list; the register of the IEEE is not shipped with openlog.

| State | Means |
|---|---|
| `new` | nobody has decided |
| `install` | an agent will be installed; the console leads to the install command, with the name filled in when it is known |
| `cannot_install` | with the reason, which is required |
| `not_ours` | somebody else's |
| `ignored` | until a date, at most a year ahead; then it is `new` again |

A decision belongs to the machine and stays when its address changes.

**Hosts without the security sensor** are on the same page: Linux hosts that reported in the last 24 hours and never had [the sensor](security-sensor.md).

## 5. New machines as findings

**A new port** on a machine that an earlier discovery found is reported under the same switch (`openlog.machine-port-new`, medium, D-187): a machine without an agent cannot say so itself. The first look at a machine is its baseline.

**A port that must stay closed, or a machine that must stay off,** is better watched every minute than at the next discovery: create a synthetic check of the type TCP for it, and an alert rule on the metric `synthetics.check.success` with the attribute `check.id` of that check and the condition *above 0*. It fires as soon as something answers.

Off by default. When it is switched on (`PUT /machines/settings`), the built-in rule `openlog.machine-new` (medium) opens a finding for a machine that turns up from then on, if somebody who sees it has been looking for at least **7 days**: a host since its first neighbours, the scanner since its first look at that network. A
host that was silent for 7 days starts to learn again. The finding goes the way of all [security findings](security.md) (medium: with the daily digest), and closes when somebody decides or an agent reports. It needs
`OPENLOG_SECURITY_RULES_ENABLED`; the list does not.

## 6. Permissions and audit

| What | Who |
|---|---|
| read the list | everybody who reads hosts (viewer and higher, API keys too); not the roles `findings_writer` and `scanner` |
| decide, switch the finding on | `security.write`: admin, owner |
| hosts without the sensor | `security.read`: admin, owner |
| networks for the scanner | `security.scanner.manage`: signed-in admins and owners, on a device after a [step-up](api.md#step-up-on-a-device) |

Audit log: `discovery.machine.decide`, `discovery.settings.update`, and the scanner's own events for targets and scans. Machines and the setting are part of the organization's data export.

## 7. What was tested

Unit tests cover the matching, the guess and the parsers. Against containers on a Docker network (arm64): the neighbour table over netlink and from `/proc/net/arp`, as root and without any privilege; a discovery of a /24 with an SSH server, a web server, a listener on port 9100 (which received no byte), a container
without open ports, and an address that was left out. From the inventory to the closed entry, and a scan from claim to result, against a real PostgreSQL and ClickHouse.

**Not proven by this:** a real network with switches, routers and printers, a large one, IPv6 neighbours outside a unit test, and how the guess does on real devices.
