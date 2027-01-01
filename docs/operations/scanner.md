# Security scanner

`openlog-scanner` is an optional container that scans your hosts, domains, container images and GitHub accounts on a schedule and turns what it finds into
[security findings](../contracts/security.md). It is off by default. How it decides and what it refuses is in [contracts/scanner.md](../contracts/scanner.md).

Read this first: **checks can run commands on the machines they scan.** To prove a hole, a check uses it. Scan only what you are allowed to, and not for the first time on a busy day.

## 1. Install (Docker Compose)

1. In the console, open **Settings → API keys** and create a key with the role **Scanner**.
2. Put it into `.env` and start the container:

   ```sh
   echo "OPENLOG_SCANNER_API_KEY=ola_..." >> .env
   docker compose --profile scanner up -d --build openlog-scanner
   ```

3. Open **Security → Scanner**. The scanner is listed within a minute. Read the text, agree, choose the time window and save.
4. Add targets there. A domain shows the record to publish as proof.

**Scan now** does not wait for the time window.

The scanner can run on another machine, and should when the hosts are not reachable from openlog's. Set `OPENLOG_SCANNER_API_URL=https://apm.resoft.org` there; it needs no other connection to openlog.

### Kubernetes

```sh
helm upgrade openlog deploy/helm/openlog --reuse-values --set scanner.enabled=true --set scanner.apiKey=ola_...
```

Nothing can connect to the pod (NetworkPolicy). Choose a node that reaches your hosts with `scanner.nodeSelector`.

## 2. OpenVAS

Network services of hosts are scanned with OpenVAS, which runs as Greenbone's own containers next to the scanner: the scan engine, its feed and a Redis. Greenbone's management layer (gvmd, its PostgreSQL, its web interface) is not needed.

```sh
echo "OPENLOG_SCANNER_OPENVAS_URL=http://openvasd:3000" >> .env
echo "OPENLOG_SCANNER_OPENVAS_API_KEY=$(openssl rand -hex 32)" >> .env
echo "OPENLOG_OPENVAS_STORAGE_KEY=$(openssl rand -hex 32)" >> .env
docker compose --profile scanner --profile openvas up -d
```

On Kubernetes: `--set scanner.openvas.enabled=true`. The engine needs the capabilities `NET_RAW` and `NET_ADMIN`, which a namespace with the `restricted` policy refuses.

The first start loads the feed for about a minute; until then the scanner page says that OpenVAS is not ready.

**Keep it away from everybody else.** Whoever reaches the engine's API can scan whatever it reaches. Compose gives it a network that only `openlog-scanner` shares, and Helm puts it on the pod's loopback interface. Do not publish port 3000.

**A newer feed.** The images are pinned by digest, and the checks are as old as they are. To use the newest feed, set the tags in `.env` and load them into the volumes again:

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
Without it the scanner page says so and nothing is scanned. `OPENLOG_SCANNER_PRESSURE_REQUIRED=false` scans anyway, with nothing watching the machine; the time window and the container limits still apply. Limits: [config.md](../contracts/config.md).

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

Create a [fine-grained token](https://github.com/settings/personal-access-tokens) for the account, with **read-only** repository permissions *Administration*, *Actions*, *Attestations*, *Contents*, *Metadata*, *Pull requests* and *Webhooks*, and for an organization the read-only organization permissions
*Administration*, *Members* and *Webhooks*. Give it to the scanner as `OPENLOG_SCANNER_GITHUB_TOKEN`; openlog never sees it. A permission that is missing makes the scan partial and is named there. Classic tokens that can write are refused.

The checks were tested against a simulated API, not against a real account. Look at the first results with that in mind.

## 6. Domains

SPF, DMARC and DKIM are read through the system's DNS. Certificates come from [crt.sh](https://crt.sh), which learns the names of your domains that way; `OPENLOG_SCANNER_CT_URL=off` leaves them out. crt.sh is often busy, and the scan is then partial.

## 7. When something is wrong

| You see | Reason |
|---|---|
| No scanner has asked for work | the container does not run, its key is wrong or was revoked: `docker compose logs openlog-scanner` |
| Paused | the machine is under pressure, or its pressure is not known (§3) |
| A target is never scanned | the window is too short for all targets, its domain is not proven, or no scanner has that engine ready |
| "the host does not have this address" | the host has not sent an inventory for a day, or its address moved. Add it again with the new one |
| "another host reports the same one" | two hosts report one address, for example a virtual one that moves between them |
| Partial, again and again | the reason is next to the run; findings of that target are not closed until a run is complete |

To stop everything, switch scanning off in the console, or stop the container: a running scan then reports what it has and is partial. Before you go back to a version without the scanner, revoke its key.
