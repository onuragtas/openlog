# Scan repositories

openlog does not read your source code. Scans of a repository run in its own CI, and openlog takes their results as [security findings](../contracts/security.md): one list with everything else, with an owner and a fix target, closed by the scan that no longer sees the problem.

The ready script looks for four things:

| Scan | Tool | Finds | Severity |
|---|---|---|---|
| `secrets` | [gitleaks](https://github.com/gitleaks/gitleaks) | passwords, tokens and keys in the **whole history**, also those removed later | high |
| `code` | [Opengrep](https://github.com/opengrep/opengrep) with its public rules | flaws in the code, such as SQL injection | by rule |
| `config` | [Trivy](https://github.com/aquasecurity/trivy) | unsafe settings in Dockerfiles, Compose, Kubernetes, Helm and Terraform files | by rule |
| `go` | [govulncheck](https://go.dev/doc/security/vuln/) | known vulnerabilities in Go modules and the standard library, in every module of the repository | high when your code calls the vulnerable function, else low |

## Set it up on GitHub

1. In openlog, create an API key with the role **Findings writer** under **Settings → API keys**. It can send results and do nothing else, not even read.
2. In the repository, or once for the whole organization, create the secret `OPENLOG_FINDINGS_KEY` and the variable `OPENLOG_URL`, such as `https://apm.resoft.org`.
3. Copy two files into the repository:

   ```sh
   mkdir -p .github/workflows
   curl -fsSL -o .github/openlog-scan.sh https://raw.githubusercontent.com/onuragtas/openlog/master/deploy/ci/repository-scan.sh
   curl -fsSL -o .github/workflows/openlog-scan.yml https://raw.githubusercontent.com/onuragtas/openlog/master/deploy/ci/openlog-scan.yml
   ```

4. Read them, commit them, and start the workflow **openlog-scan** once by hand. After that it runs every day.

The results are under **Security → Findings**, and the scans under **Security → Scans**. A scan that stops coming is a finding of its own after 26 hours.

## Other CIs

The script needs Linux, bash, git, curl and tar, and the full history of the repository. On GitLab, as a scheduled pipeline:

```yaml
openlog-scan:
  image: debian:12
  variables: { GIT_DEPTH: "0" }
  rules: [{ if: $CI_PIPELINE_SOURCE == "schedule" }]
  before_script: [apt-get update -qq, apt-get install -y -qq curl git ca-certificates]
  script: [bash ci/openlog-scan.sh]
```

On Jenkins and others, set `OPENLOG_URL`, `OPENLOG_FINDINGS_KEY`, `OPENLOG_REPOSITORY` (`owner/name`) and `OPENLOG_RUN_ID` (the build number) and run it once a day. `SCANS="secrets config"` runs only those two.

The script was run in Ubuntu 24.04 and Debian 12 containers against a stand-in for openlog. The GitLab job is an example and was not run.

## Go

- A repository without a `go.mod` is skipped. Modules in `testdata` and `vendor` are left out.
- **The standard library that is judged is that of the Go that runs the scan:** the `go` on the machine, or a newer one that `go.mod` asks for. Use the version you build with, on GitHub with `actions/setup-go` before the script; else a fixed version can hide a flaw in your builds. Where there is no Go, the script fetches a pinned one.
- The code is loaded and not run. Modules are downloaded as for a build, so private ones need the access a build has (`GOPRIVATE`, git credentials). A module that cannot be loaded makes the result partial.
- govulncheck asks `vuln.go.dev` for the advisories of the modules you use.
- An openlog older than this scan shows a vulnerable package that is imported but not called as medium instead of low.

## Good to know

- **Secrets stay where they are.** gitleaks redacts them before it writes anything, so neither openlog nor the log of the CI sees one. The finding names the file, the commit and the kind.
- **A secret that was found has to be revoked.** Removing it from the code does not help: it stays in the history and in every copy. Once it is worthless, add its fingerprint to `.gitleaksignore`, and the next scan closes the finding.
- **What leaves the CI** are rule names, file names, line numbers, and for `code` the line that was matched.
- **The tools are pinned** by version and checksum, and the rules by commit. govulncheck is built from its source in a pinned version, which Go compares with its checksum database. To update them, take the newer script.
- **A tool that fails** sends a partial result. That is a finding, and closes none.
- GitHub's own alerts need none of this: the [scanner](scanner.md#_5-github) reads them.
