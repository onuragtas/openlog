# Security scanner

`openlog-scanner` is an optional container that scans your hosts, domains, container images and GitHub accounts on a schedule and turns what it finds into
[security findings](../contracts/security.md). It is off by default. How it decides and what it refuses is in [contracts/scanner.md](../contracts/scanner.md).

Read this first: **checks can run commands on the machines they scan.** To prove a hole, a check uses it. Scan only what you are allowed to, and not for the first time on a busy day.

## 1. Install

**If this installation is open to others** (open sign-up or SaaS mode), the scanner page first says that scanning is not switched on. An operator (`OPENLOG_SUPERADMIN_EMAILS`) opens **Operator → your organization → Allow scanning** once.

1. In the console, open **Security → Scanner** and press **Set up a scanner**. Admins and owners can. In the mobile app it is under **Security → Settings → Scanner**, where the command can be shared; the app asks for your password. Targets are added in a browser.
2. Choose where it runs and copy the command. It looks like this:

   ```sh
   curl -fsSL https://github.com/onuragtas/openlog/releases/latest/download/install-server.sh | sudo sh -s -- --scanner-code ole_...
   ```

3. Run it on that machine, as root. The page shows the scanner as soon as it is connected.
4. On the same page read what a scan does, agree, choose the time window and save. Then add targets. A domain shows the record to publish as proof.

**Scan now** does not wait for the time window. Only OpenVAS scans hosts: until [OpenVAS is installed](#_2-openvas), the target says that its scan cannot start.

The code works once and for 30 minutes. The scanner exchanges it for an API key of its own, which it keeps in its Docker volume `scanner-state`; nobody sees the key, and it is in no file of the installation.
Creating another code makes an unused one worthless.

**On the machine that runs openlog** the command uses the installation in `/opt/openlog-server`; add `--dir` when it is elsewhere. It changes the scanner's settings in `.env` and the scanner's container, and nothing else.

**On another machine** choose that in the console, and the command gets `--api-url https://apm.resoft.org`. It needs Docker there and writes to `/opt/openlog-scanner`. Use this when your hosts are not reachable from openlog's machine. The
scanner needs no other connection to openlog. Give it an `https://` address: its key and the GitHub token cross the network.

**Run it again** whenever you like: a scanner that is set up stays as it is, and the code is not used. To update the scanner by hand, run it with `--scanner` instead of a code.

**Updates.** When openlog updates itself (`openlog-updater`), a scanner of the same Compose installation is brought to the same release. A scanner that is older than the running openlog catches up at the next check when `OPENLOG_UPDATER_MODE` is `auto`, inside the
maintenance window; with `notify` it waits for the next update. A scan that is running is interrupted. When the new scanner does not start, the old one comes back and openlog's update still counts. A scanner that is stopped or has an image of your own is left alone, and so are the OpenVAS containers.
Nothing updates a scanner on another machine: run the command there with `--scanner` and `--api-url`.

### Settings

**What the scanner does** on the same page sets which scans run, how fast Nuclei is, where certificates are looked up, and the GitHub token (§5). Scanners take a change over within a minute, or after the scan they are in.
A variable in the scanner's environment wins over the page, and the page says so.

### Remove

**Remove** next to a scanner revokes its key. It stops at once, says so in its log and does not ask again. Then delete the container:

```sh
cd /opt/openlog-server
docker compose -p openlog --profile scanner rm -sf openlog-scanner
```

With OpenVAS, add `--profile openvas` and the services `openvasd openvas-redis`. On another machine: `cd /opt/openlog-scanner && docker compose down -v`.

### Kubernetes

```sh
helm upgrade openlog deploy/helm/openlog --reuse-values --set scanner.enabled=true --set scanner.enrollCode=ole_...
```

Take the code out of the command the console shows. The key is kept on a PersistentVolume of 10 MiB, so that a new pod still has it. Nothing can connect to the pod (NetworkPolicy). Choose a node that reaches your hosts with `scanner.nodeSelector`.
This was checked by rendering the chart, not on a cluster.

### With an API key of your own

Instead of a code you can create a key with the role **Scanner** under **Settings → API keys** and give it to the scanner yourself, for example when its configuration comes from a secret store. Such a key wins over a code.
It gets everything from the console but the GitHub token, because openlog cannot know who else has the key.

```sh
echo "OPENLOG_SCANNER_API_KEY=ola_..." >> .env
docker compose --profile scanner up -d --build openlog-scanner
```

On another machine also set `OPENLOG_SCANNER_API_URL=https://apm.resoft.org`. On Kubernetes: `--set scanner.apiKey=ola_...`, or `scanner.existingSecret.name`.

## 2. OpenVAS

Network services of hosts are scanned with OpenVAS, which runs as Greenbone's own containers next to the scanner: the scan engine, its feed and a Redis. Greenbone's management layer (gvmd, its PostgreSQL, its web interface) is not needed.

Tick **Also scan network services with OpenVAS** before you copy the command, or add it later to the scanner that is there:

```sh
curl -fsSL https://github.com/onuragtas/openlog/releases/latest/download/install-server.sh | sudo sh -s -- --openvas
```

It makes the two keys the engine needs and downloads about 5 GB. First it looks at the machine's memory: with less than 16 GB beside openlog, or 8 GB on another machine, it changes nothing and says so. `--ignore-memory` starts it anyway.

By hand:

```sh
echo "OPENLOG_SCANNER_OPENVAS_URL=http://openvasd:3000" >> .env
echo "OPENLOG_SCANNER_OPENVAS_API_KEY=$(openssl rand -hex 32)" >> .env
echo "OPENLOG_OPENVAS_STORAGE_KEY=$(openssl rand -hex 32)" >> .env
docker compose --profile scanner --profile openvas up -d
```

On Kubernetes: `--set scanner.openvas.enabled=true`. The engine needs the capabilities `NET_RAW` and `NET_ADMIN`, which a namespace with the `restricted` policy refuses.

The first start loads the feed for about a minute; until then the scanner page says that OpenVAS is not ready. Once it is there, **What the scanner does** switches its scans off and on without touching the containers.

**Keep it away from everybody else.** Whoever reaches the engine's API can scan whatever it reaches. Compose gives it a network that only `openlog-scanner` shares, and Helm puts it on the pod's loopback interface. Do not publish port 3000.

**A newer feed.** The images are pinned by digest, and the checks are as old as they are. Greenbone builds the feed every day and does not keep every old image, so the pinned one can be gone. The installer then takes the newest and writes it to `.env`.
By hand, and on Kubernetes (`scanner.openvas.images.feed` and `.notus`), set it yourself. To use the newest feed, set the tags in `.env` and load them into the volumes again:

```sh
echo "OPENLOG_OPENVAS_FEED_IMAGE=registry.community.greenbone.net/community/vulnerability-tests:latest" >> .env
echo "OPENLOG_OPENVAS_NOTUS_IMAGE=registry.community.greenbone.net/community/notus-data:latest" >> .env
docker compose --profile openvas pull openvas-feed openvas-notus
docker compose --profile openvas up -d --force-recreate openvas-feed openvas-notus openvasd
```

Findings keep their identity across feeds. Engine and feed come from different releases then, which has not been tested.

## 3. What it needs

Measured on arm64 with throwaway targets, on 2027-01-01:

| | Memory | Disk | Time |
|---|---|---|---|
| `openlog-scanner` waiting | 15 MiB | image 0.5 GB | |
| Nuclei, one web server | 1.0 GiB at most | | 5 min for one port at 30 requests/s, about 8 300 requests |
| Trivy, one image | small beside the above | 2.0 GB for the vulnerability database | seconds, after the database was loaded (it is loaded again every day) |
| OpenVAS engine | 75–130 MiB waiting, 0.7 GiB while it loads the feed; 1.4 GiB at most with the file cache | 1.3 GB volumes, 4.9 GB images | 25 s to 2 min per host with one service, all TCP ports |
| its Redis | 400–450 MiB | | |

Limits in Compose: scanner 1.5 CPUs and 2 GB, engine 2 CPUs and 3 GB, Redis 1 CPU and 1 GB. Without OpenVAS 2 GB of free memory are enough. **With OpenVAS on the machine that runs openlog, plan at least 16 GB and an SSD.**

Not tested: amd64 at run time, hard disks, hosts with very many services.

### Pressure

The scanner does not start, and stops, while the machine waits for its resources. It reads `/proc/pressure`, which needs a kernel with PSI (Linux 4.20 or newer; on RHEL and its relatives add the kernel parameter `psi=1`).
Without it the scanner page says so and nothing is scanned. `OPENLOG_SCANNER_PRESSURE_REQUIRED=false` scans anyway, with nothing watching the machine; the time window and the container limits still apply. Limits: [config.md](../contracts/config.md). They say when a scan may start. One that runs already is stopped above 90 % processor and 60 % disk pressure, or above your limit if that is higher.

It sees the machine it runs on. When openlog runs elsewhere, openlog's load does not stop it.

## 4. Prepare your hosts

- **Scanner addresses.** Enter the addresses your hosts see the scanner come from under **Security → Scanner**: for Compose that is the address of the Docker host, for Kubernetes the one of the node. The Docker host itself sees the container's own address instead (`docker inspect` on `openvasd`), which can change when the container is created again. Otherwise log rules of your own can report the scan. Logins that succeed are always reported.
- **OpenSSH 9.8 and newer** turns away an address that connects often without logging in. The scan is then partial. Exempt the scanner in `sshd_config`:

  ```
  PerSourcePenaltyExemptList 10.0.0.5
  ```

- **fail2ban** and similar tools need the same exception.
- **Firewalls.** A host without any open port from the scanner's point of view is a failed scan, not a clean one.

## 5. GitHub

Create a [fine-grained token](https://github.com/settings/personal-access-tokens) for the account, with access to all repositories and these **read-only** permissions. Each one is for something; without it, those checks say nothing:

| Permission | For |
|---|---|
| Repository: *Administration* | branch protection, deploy keys, workflow permissions, unusual clones |
| Repository: *Contents*, *Pull requests*, *Metadata* | workflow files that changed without a review, releases, collaborators |
| Repository: *Webhooks*, *Attestations* | webhooks, signed releases |
| Repository: *Dependabot alerts*, *Code scanning alerts*, *Secret scanning alerts* | GitHub's own alerts. The secret itself is never read |
| Account: *Email addresses* | a new address on the account |
| Organization: *Administration*, *Members*, *Webhooks*, by an owner | two-factor authentication of every member, apps, new members |

Enter it under **Security → Scanner**. openlog stores it encrypted with `OPENLOG_SECRETS_KEY`, gives it only to scanners of your organization that were set up with a code, and shows it to nobody again.
It is for one address: whoever changes the address of the GitHub API has to enter the token again. To keep it out of openlog, give it to the scanner as `OPENLOG_SCANNER_GITHUB_TOKEN` instead. Classic tokens that can write are refused.

**What is missing is said once:** the finding *The GitHub token may not read everything that is checked* names every permission that is missing. If you do not want a check, accept that finding. GitHub shows whether **your own account** has a second factor only to a classic token with the scope `read:user`, which in turn sees no private repository. With a fine-grained token the finding stays as a note; check that one setting yourself.

**Every 6 hours** the scanner looks again, whatever the time window says, and reports what is new: keys, e-mail addresses, apps, collaborators, deploy keys, webhooks, a repository that was made public or is gone, a workflow that changed without a review. The first scan is the baseline and reports none of it, so look through the account once yourself.
How that works is in [contracts/scanner.md](../contracts/scanner.md#_4-4-what-is-new-since-the-last-scan).

The checks were tested against a simulated API, not against a real account. Look at the first results with that in mind.

## 6. Domains

The records of a domain are read every 6 hours, through the system's DNS: SPF, DMARC, DKIM, and whether its name servers or mail servers changed.

Once a day the scanner also reads the certificate logs and looks up names that resemble the domain. Certificates come from [crt.sh](https://crt.sh), which learns the names of your domains that way; switch **Look for certificates of the domains** off to leave them out. crt.sh is often busy. Then the scan goes on without it, and only after three days a finding says so.

You get a finding for:

- a certificate for a name that no earlier certificate had, or from an issuer you did not expect;
- a name that points to something that is gone, and that somebody else could take over;
- a similar name that somebody registers, or that begins to take e-mail. Up to 400 such names are looked up in the DNS of the scanner's machine. Names you own yourself: add them as targets, and they are left out.

The addresses of the domain also get one DNS question. A server that looks up names of other domains for everybody is a finding (high): attackers use it to flood others. To check your DNS server, add its name, such as `ns1.example.com`, as a target. If every domain has this finding, your router or provider answers DNS questions in their place.

**The web site** is looked at at night, before Nuclei runs: does it let any other site read its answers (CORS), are its session cookies protected, does plain HTTP lead to HTTPS, does it still accept TLS 1.0 or 1.1, and which protective headers are missing. Only the start page is read, without a login, so cookies that appear after the login are not seen.

What exists at the first scan is the baseline of what is new. Nuclei scans of a domain still run at night, as often as the target says.

## 7. Who is on a network

Add a target of the kind **Private network** to find machines that have no agent: a private network of at most /22 that one of your hosts is in. The scanner opens a few connections to each address and looks for no holes. With 30 requests per second a /22 takes about 8 minutes.
The result is under **Inventory → Machines without an agent**, not among the findings. Hosts that have an agent are left alone.

Your hosts report the machines they already know without this, so first look whether something is missing there. A firewall between the scanner and the network hides machines; one that answers for every address makes the scan partial. Run from a container the scanner cannot see hardware addresses, so a machine that no host sees
either is known by its address only. Details: [contracts/discovery.md](../contracts/discovery.md).

## 8. When something is wrong

| You see | Reason |
|---|---|
| The command says that the code was already used, is too old or not known | create a new one in the console. If you did not use it yourself, remove the scanner that did |
| The command cannot reach openlog | the address after `--api-url` has to be reachable from that machine and from its containers |
| The scanner's log says that it has no key, or that its key is no longer accepted | its volume is gone, or it was removed: create a new code and run the command. Remove the old entry in the console |
| Silent | the container does not run: `docker compose -p openlog --profile scanner logs openlog-scanner` |
| Key revoked | its key was revoked under Settings → API keys. Remove it, and set it up again |
| A setting on the page does nothing | the scanner has it from its environment; the page says which |
| Paused | the machine is under pressure, or its pressure is not known (§3). On a machine with install-server.sh, put a changed limit into `.env` and run the command with `--scanner` |
| A target is never scanned | the window is too short for all targets, its domain is not proven, or no scanner has that engine ready |
| "the host does not have this address" | the host has not sent an inventory for a day, or its address moved. Add it again with the new one |
| "another host reports the same one" | two hosts report one address, for example a virtual one that moves between them |
| The version of the Nuclei templates has a note | the newest templates could not be fetched, and those from before are used. The scanner needs `github.com` and `codeload.github.com` for it, or switch it off under **What the scanner does** |
| Partial, again and again | the reason is next to the run; findings of that target are not closed until a run is complete |

To stop everything, switch scanning off in the console, or stop the container: a running scan then reports what it has and is partial. Before you go back to a version without the scanner, remove it in the console.
