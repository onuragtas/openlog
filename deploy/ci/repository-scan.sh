#!/usr/bin/env bash
# Scans a repository for secrets (whole history), flaws in the code, unsafe configuration and, in Go, vulnerable functions that the code calls, and
# sends the results to openlog as findings
# (docs/operations/repository-scans.md). Runs in any CI on Linux with bash, git, curl and tar; copy it into your repository.
#
#   OPENLOG_URL           https://apm.example.com
#   OPENLOG_FINDINGS_KEY  an API key with the role findings_writer: it can send results and nothing else
#   OPENLOG_REPOSITORY    owner/name; on GitHub and GitLab it is known
#   OPENLOG_RUN_ID        names this run; on GitHub and GitLab it is known
#   OPENLOG_NEXT_WITHIN   how soon the next scan is expected (26h); later, openlog reports that it is overdue
#   SCANS                 secrets code config go
#
# Secrets are redacted by the scanner before anything is written to a file: neither openlog nor the log of the CI gets to see one.
# shellcheck disable=SC2034 # sum() reads the checksums by their name
set -euo pipefail

GITLEAKS_VERSION=8.30.1
GITLEAKS_SHA256_x86_64=551f6fc83ea457d62a0d98237cbad105af8d557003051f41f3e7ca7b3f2470eb
GITLEAKS_SHA256_aarch64=e4a487ee7ccd7d3a7f7ec08657610aa3606637dab924210b3aee62570fb4b080
TRIVY_VERSION=0.77.0
TRIVY_SHA256_x86_64=c9504e6ff8184b91e8e7266c84ad8538f76347f1e5488e07cb083855883cd9a6
TRIVY_SHA256_aarch64=fd74c0251b136a68532f1cdbe38c3a52c2da1b4f11b0b81f643babfbc36ca595
OPENGREP_VERSION=2.3.0
OPENGREP_SHA256_x86_64=d4bbf1f13eb9d56aca7b4d61a1976fa81008bfe948745852c9d42f93053e9f07
OPENGREP_SHA256_aarch64=421c14870117f5d49d39ff9b0b1104a66b43ab377b7f6e314ad39271fd1d48cd
# The rules of Opengrep, by commit.
OPENGREP_RULES=f1d2b562b414783763fd02a6ed2736eaed622efa

# Built from its source, which Go checks against its public checksum database. Go itself is only fetched where there is none.
GOVULNCHECK_VERSION=1.11.0
GO_VERSION=1.27.5
GO_SHA256_x86_64=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91
GO_SHA256_aarch64=6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb

: "${OPENLOG_URL:?}" "${OPENLOG_FINDINGS_KEY:?}"
repository=${OPENLOG_REPOSITORY:-${GITHUB_REPOSITORY:-${CI_PROJECT_PATH:?set OPENLOG_REPOSITORY}}}
run=${OPENLOG_RUN_ID:-${GITHUB_RUN_ID:-${CI_PIPELINE_ID:?set OPENLOG_RUN_ID}}}-${GITHUB_RUN_ATTEMPT:-1}
scans=${SCANS:-secrets code config go}
arch=$(uname -m)
src=$PWD
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fetch() { # url sha256 file
  curl -fsSL --retry 3 -o "$tmp/$3" "$1"
  echo "$2  $tmp/$3" | sha256sum -c - >/dev/null || { echo "$3 is not the file it should be" >&2; exit 1; }
}
sum() { local v="$1_SHA256_$arch"; echo "${!v:?$arch is not supported}"; }

enc() { # percent-encodes a value of the query
  local LC_ALL=C s=$1 i c
  for ((i = 0; i < ${#s}; i++)); do
    c=${s:i:1}
    case $c in [a-zA-Z0-9._~-]) printf %s "$c" ;; *) printf '%%%02X' "'$c" ;; esac
  done
}

# send SCANNER STARTED EXIT-CODE: a tool that failed has seen only a part, and openlog then closes nothing.
send() {
  local status=complete
  [ "$3" = 0 ] || status=partial
  [ -s "$tmp/$1.sarif" ] || echo '{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"'"$1"'"}}}]}' > "$tmp/$1.sarif"
  curl -fsS --retry 3 -H @- -H 'Content-Type: application/sarif+json' --data-binary "@$tmp/$1.sarif" -o /dev/null \
    "${OPENLOG_URL%/}/api/v1/security/results/sarif?scanner=$1&run_id=$(enc "$run")&scope=$(enc "repository:$repository")&status=$status&started_at=$(enc "$2")&next_within=${OPENLOG_NEXT_WITHIN:-26h}" \
    <<< "Authorization: Bearer $OPENLOG_FINDINGS_KEY"
  echo "$1: $status"
}
# reachable DIR: scans one Go module and adds its run to $tmp/runs. The results name go.mod; for a module below the root its directory is put before it.
reachable() {
  local v at
  # A program cannot read modules that need a newer Go than it was built with.
  v=$(cd "$src/$1" && go env GOVERSION) || return 1
  v=${v%% *}
  [ -x "$tmp/vuln-$v/govulncheck" ] ||
    (cd "$tmp" && GOBIN="$tmp/vuln-$v" GOTOOLCHAIN="$v+auto" go install "golang.org/x/vuln/cmd/govulncheck@v$GOVULNCHECK_VERSION") || return 1
  (cd "$src/$1" && "$tmp/vuln-$v/govulncheck" -format sarif ./...) > "$tmp/module" || return 1
  at=
  [ "$1" = . ] || at=$(printf %s "$1/" | sed 's/[&|\\]/\\&/g')
  awk '/^  "runs": \[$/ { on = 1; next } /^  \]/ { on = 0 } on' "$tmp/module" | sed "s|\"uri\": \"go.mod\"|\"uri\": \"${at}go.mod\"|" > "$tmp/run"
  [ -s "$tmp/run" ] || return 1
  [ ! -s "$tmp/runs" ] || echo , >> "$tmp/runs"
  cat "$tmp/run" >> "$tmp/runs"
}
now() { date -u +%Y-%m-%dT%H:%M:%SZ; }

failed=0
for scan in $scans; do
  started=$(now) code=0
  case $scan in
  secrets)
    if [ "$(git rev-parse --is-shallow-repository)" = true ]; then
      echo "the CI fetched a part of the history only; fetch all of it (fetch-depth: 0)" >&2
      exit 1
    fi
    a=x64; [ "$arch" = aarch64 ] && a=arm64
    fetch "https://github.com/gitleaks/gitleaks/releases/download/v$GITLEAKS_VERSION/gitleaks_${GITLEAKS_VERSION}_linux_$a.tar.gz" "$(sum GITLEAKS)" gitleaks.tgz
    tar xzf "$tmp/gitleaks.tgz" -C "$tmp" gitleaks
    "$tmp/gitleaks" git "$src" --redact --no-banner --exit-code 0 -f sarif -r "$tmp/gitleaks.sarif" || code=$?
    send gitleaks "$started" "$code" ;;
  code)
    a=x86; [ "$arch" = aarch64 ] && a=aarch64
    fetch "https://github.com/opengrep/opengrep/releases/download/v$OPENGREP_VERSION/opengrep_linux_$a" "$(sum OPENGREP)" opengrep
    chmod +x "$tmp/opengrep"
    git init -q "$tmp/rules"
    git -C "$tmp/rules" fetch -q --depth 1 https://github.com/opengrep/opengrep-rules "$OPENGREP_RULES"
    git -C "$tmp/rules" checkout -q FETCH_HEAD
    configs=()
    for l in bash c csharp dockerfile generic go java javascript kotlin php python ruby rust scala swift terraform typescript; do
      [ -d "$tmp/rules/$l" ] && configs+=(--config "$tmp/rules/$l")
    done
    (cd "$src" && "$tmp/opengrep" scan --quiet --severity ERROR --severity WARNING "${configs[@]}" --sarif-output="$tmp/opengrep.sarif" . > /dev/null) || code=$?
    send opengrep "$started" "$code" ;;
  config)
    a=64bit; [ "$arch" = aarch64 ] && a=ARM64
    fetch "https://github.com/aquasecurity/trivy/releases/download/v$TRIVY_VERSION/trivy_${TRIVY_VERSION}_Linux-$a.tar.gz" "$(sum TRIVY)" trivy.tgz
    tar xzf "$tmp/trivy.tgz" -C "$tmp" trivy
    "$tmp/trivy" config --quiet --cache-dir "$tmp/cache" --severity MEDIUM,HIGH,CRITICAL --format sarif -o "$tmp/trivy-config.sarif" "$src" || code=$?
    send trivy-config "$started" "$code" ;;
  go)
    git ls-files -z -- go.mod '**/go.mod' ':!testdata/**' ':!**/testdata/**' ':!vendor/**' ':!**/vendor/**' > "$tmp/modules"
    if [ ! -s "$tmp/modules" ]; then
      echo "govulncheck: no go.mod, nothing to do"
      continue
    fi
    if ! command -v go > /dev/null; then
      a=amd64; [ "$arch" = aarch64 ] && a=arm64
      fetch "https://go.dev/dl/go$GO_VERSION.linux-$a.tar.gz" "$(sum GO)" go.tgz
      tar xzf "$tmp/go.tgz" -C "$tmp" go
      export PATH="$tmp/go/bin:$PATH"
    fi
    : > "$tmp/runs"
    while IFS= read -r -d '' mod; do
      dir=$(dirname "$mod")
      reachable "$dir" || { echo "govulncheck: cannot scan $dir" >&2; code=1; }
    done < "$tmp/modules"
    { echo '{"version":"2.1.0","runs":['; cat "$tmp/runs"; echo ']}'; } > "$tmp/govulncheck.sarif"
    [ -s "$tmp/runs" ] || rm "$tmp/govulncheck.sarif"
    send govulncheck "$started" "$code" ;;
  *) echo "unknown scan $scan" >&2; exit 1 ;;
  esac
  [ "$code" = 0 ] || failed=1
done
exit "$failed"
