#!/usr/bin/env bash
# Looks for known vulnerabilities in what openlog ships (.github/workflows/vulnerability-scan.yml; docs/operations/ci.md).
#
#   scripts/vuln-scan.sh go    govulncheck in the Go modules of the repository: fails on a vulnerability the code reaches
#   scripts/vuln-scan.sh npm   npm audit --omit=dev in every published or served npm package: fails from severity high on
#
# Both ask public databases (vuln.go.dev, registry.npmjs.org). npm gets the names and versions of the packages in the lockfile.
set -euo pipefail

cd "$(dirname "$0")/.."
# What users run: the console, the documentation site and the SDKs. Test applications are left out.
npm_packages=(web docs agents/browser agents/node)
govulncheck=golang.org/x/vuln/cmd/govulncheck@v1.11.0

group() { if [ -n "${GITHUB_ACTIONS:-}" ]; then echo "::group::$1"; else echo "== $1"; fi; }
endgroup() { if [ -n "${GITHUB_ACTIONS:-}" ]; then echo "::endgroup::"; fi; }

failed=()
case ${1:-} in
go)
	bin=$(mktemp -d)
	trap 'rm -rf "$bin"' EXIT
	# Built with the toolchain that builds the release, whose standard library is checked too.
	GOBIN=$bin go install "$govulncheck"
	while IFS= read -r mod; do
		dir=$(dirname "$mod")
		group "$dir"
		(cd "$dir" && GOOS=linux "$bin/govulncheck" ./...) || failed+=("$dir")
		endgroup
	done < <(git ls-files 'go.mod' '**/go.mod' ':!agents/php/prototype-a') # an experiment that is not built any more
	;;
npm)
	for dir in "${npm_packages[@]}"; do
		group "$dir"
		(cd "$dir" && npm audit --omit=dev --package-lock-only --audit-level=high) || failed+=("$dir")
		endgroup
	done
	;;
*)
	echo "usage: $0 go|npm" >&2
	exit 2
	;;
esac

if [ ${#failed[@]} -gt 0 ]; then
	echo "vulnerable: ${failed[*]}" >&2
	exit 1
fi
echo "no known vulnerability ($1)"
