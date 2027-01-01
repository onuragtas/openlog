# Contract: Origin of running programs (D-176)

Does what runs in production come from the CI? The CI says what it built, the hosts say what runs, and openlog compares the hashes. A program that somebody copied by hand, built on the host or replaced after a break-in has a hash that no build produced. How to
set it up is in [the guide](../guide/program-origin.md).

This file is binding for `internal/security/origin*.go`, the tables `security_builds`, `security_build_artifacts` and `security_origin_*` (`0145_security_program_origin.sql`), the sensor event `openlog.security.programs` and the API below
`/api/v1/security/origin` and `/api/v1/security/builds`.

## 1. What it shows, and what it does not

- It compares **what runs**, not what lies on the disk. A file that was replaced is seen when its service is started again.
- It trusts the CI. Whoever holds the CI's key, or can change the pipeline, can make any program look right.
- **Services that run on an interpreter are out of scope** (Python, Node.js, PHP, Java, shells): their code is not one file, and the hash of `node` says nothing about it. They are listed as "cannot be checked". Shipped as an image, they are covered.
- Programs are covered where the [security sensor](security-sensor.md) runs, images where the infra agent reads Docker, containerd or CRI-O.
- What the sensor reports is signed by the host. The container inventory is signed only where [host identity](host-identity.md) is on.

## 2. What the CI sends

```sh
curl -fsS https://apm.resoft.org/api/v1/security/builds \
  -H "Authorization: Bearer $OPENLOG_BUILD_KEY" -H 'Content-Type: application/json' -d '{
  "job": "acme/shop", "build": 42, "commit": "0123456789abcdef0123456789abcdef01234567",
  "built_at": "2027-01-05T02:00:00Z",
  "artifacts": [
    {"path": "dist/api", "sha256": "3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855e"},
    {"image": "registry.example.com/shop/web:42", "digest": "sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"}]}'
```

- `build` is a number or a name. `commit` (7–64 hexadecimal digits) and `built_at` (default: now) are optional.
- An artifact is either a file with its SHA-256 or an image with its digest. The path and the image name are for people; only the hash is compared. At most 1000 artifacts and 1 MiB per request.
- A wrong artifact refuses the whole request with its place in the list, so that the pipeline fails and not the check.
- The same job, build and commit again adds what is new, so several jobs can report one build.

**The key.** The role `build_writer` exists for API keys only. Such a key can send builds and nothing else, not even read. openlog never asks a CI for anything and needs no access to one.

Builds are kept for 400 days, and as long as something they produced runs.

## 3. What the hosts send

**Programs.** The sensor looks every 5 minutes at the processes of systemd services and sends `programs` ([security-sensor.md](security-sensor.md) §3) when the list changed, and every hour. It reads `/proc/<pid>/exe`, which is the program that was started, also when its file has been replaced since.

- Main processes count at once, other processes of a service after a minute. Sessions of users and processes in containers are left out.
- Left out: programs in `/usr/bin`, `/usr/lib` and the other directories of the distribution, and every path that `dpkg` or `rpm` lists.
- At most 100 programs, 512 MiB each. A file is read once and again when it changed (device, inode, size, change times) or after a day, in small pieces with pauses, at a quarter of the sensor's CPU budget and only while the sensor as a whole uses less than 70% of it. That is about 1 MB a second: in our test a host with ten programs of 100 MB sent its first report after 16 minutes, and the sensor stayed at 1.2% of a CPU and 22 MB. The first look is 2 to 3 minutes after the sensor started.
- `OPENLOG_SECURITY_PROGRAMS=false` switches it off.

**Images.** The infra agent sends the registry digests of the images of running containers (`image_digests` of the container inventory). A build matches with a digest or with the image id. Of an agent that does not send digests yet nothing is concluded.

## 4. What has to come from the CI

| Setting | Meaning |
|---|---|
| `paths` | patterns of program paths, such as `/opt/*/*`. `*` is anything within one name, `/**` at the end everything below |
| `image_prefixes` | how the names of the organization's images begin, such as `registry.example.com/shop/` |
| `state` | `off` (default); `preview`: everything is compared and shown, and nothing is reported; `on` |

`on` needs at least one build that a CI has sent. The consoles say how many findings it will open before it is switched on.

**What runs already.** When a CI starts to report, everything that runs was built before. In the preview an administrator can accept it with a reason: each program exactly as it is, so that another version is checked like any other. Afterwards a program that is deployed by hand on purpose gets an
[exception](security.md#2-life-of-a-finding), with an owner and an end.

## 5. Results

| Result | When | Finding |
|---|---|---|
| `match` | a build has the hash | none |
| `waiting` | no build has it, and it was first seen less than 15 minutes ago: many pipelines deploy first and report afterwards | none |
| `unknown` | no build has it | `openlog.program-unknown-origin`, `openlog.image-unknown-origin`: high |
| `changed` | no build has it, and what ran under this name on this host before was from a build | `openlog.program-changed`: critical, sent at once |
| `unchecked` | there is no hash to compare | none |
| `outside` | no setting covers it | none |

The comparison runs every minute, images are read every 5 minutes. There is one finding per host and program path, or image name without the tag. A finding names the [deployments](security.md#10-deployments-next-to-a-change) near the change.

A finding closes by itself when a program from a build runs in its place, or a build with the hash is reported. It does **not** close when

- the host has not said for 3 hours what runs on it,
- the CI has sent nothing for 30 days,
- the program only stopped running; after 7 days it no longer counts.

The page says so when a host or the CI is silent, and while findings are on, a CI that is silent for 30 days is one low finding (`openlog.build-reports-stopped`). New findings still open while the CI is silent.

## 6. API

Permissions are those of [findings](security.md#3-permissions); `POST /security/builds` needs `security.builds.ingest` (admin, owner, and the key role `build_writer`). Audit log: `security.origin.settings.update`, `security.origin.accept`, `security.build.add`.

| Endpoint | What |
|---|---|
| `GET /security/origin`, `PUT /security/origin/settings` | settings, counts, how recent both sides are |
| `GET /security/origin/programs?host_id=&verdict=&q=` | what runs, with its build |
| `POST /security/origin/accept` | accept what runs, in the preview |
| `GET /security/builds`, `POST /security/builds` | builds |

## 7. What was tested

`agents/security/test/run.sh programs IMAGE` repeats it in containers with systemd, the sensor in the sandbox of its unit, and a real backend. Last run on 2027-01-01 on Debian 12 and Rocky Linux 9 (arm64):
a program of the CI is recognized, one that was copied by hand is a finding, one of a package is not reported, a service on Python is named as not checked, and replacing the CI's program is a critical finding. The shell commands of the steps in the guide were run against that backend.

`packaging/test/report-jenkins-builds.sh` checks the script for all of Jenkins against a directory laid out like the one of Jenkins and a server that records what it gets.

**Not tested:** the script on a real Jenkins; the steps inside GitHub Actions, GitLab CI and Jenkins themselves; a real containerd or CRI-O (their answers are simulated in unit tests); amd64.
