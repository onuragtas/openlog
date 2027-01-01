#!/bin/sh
# Unit check of the scanner helpers of scripts/install-server.sh (no containers, no network):
#
#   packaging/test/install-server-scanner.sh
#
# The compose file for a machine without openlog is cut out of deploy/compose/docker-compose.yml, so a change of that file can break it.
# With Docker Compose installed the result is also parsed by it.
set -eu

repo=$(cd "$(dirname "$0")/../.." && pwd)
script=$repo/scripts/install-server.sh
helpers=$(awk '/^(scanner_compose|scanner_image|image_repo|join_scanner_network)\(\) \{/,/^}/' "$script")
[ -n "$helpers" ] || {
	echo "helpers not found in $script" >&2
	exit 1
}
eval "$helpers"

fail=0
expect() { # description got want
	if [ "$2" != "$3" ]; then
		echo "FAIL $1: got '$2', want '$3'" >&2
		fail=1
	fi
}

expect "release image" "$(scanner_image ghcr.io/onuragtas/openlog:0.1.157 x)" "ghcr.io/onuragtas/openlog-scanner:0.1.157"
expect "mirror with a port" "$(scanner_image registry.example.com:5000/apm/openlog:1.2.3 x)" "registry.example.com:5000/apm/openlog-scanner:1.2.3"
expect "tag and digest" "$(scanner_image ghcr.io/onuragtas/openlog:0.1.157@sha256:ab x)" "ghcr.io/onuragtas/openlog-scanner:0.1.157"
expect "digest only" "$(scanner_image registry.example.com:5000/openlog@sha256:ab 0.1.157)" "registry.example.com:5000/openlog-scanner:0.1.157"

expect "repository of a tag" "$(image_repo registry.example.com:5000/openlog-scanner:1.2.3)" "registry.example.com:5000/openlog-scanner"
expect "repository of a digest" "$(image_repo registry.example.com:5000/openlog-scanner@sha256:ab)" "registry.example.com:5000/openlog-scanner"
expect "repository of a name" "$(image_repo openlog-scanner)" "openlog-scanner"

out=$(mktemp)
trap 'rm -f "$out"' EXIT
scanner_compose "$repo/deploy/compose/docker-compose.yml" >"$out"
services=$(awk '/^[a-z]/ {s = $1} s == "services:" && /^  [a-z]/ {sub(/:.*/, "", $1); print $1}' "$out" | sort | tr '\n' ' ')
expect "services" "$services" "openlog-scanner openvas-config openvas-feed openvas-gpg openvas-notus openvas-redis openvasd "
if grep -qE 'build:|ports:|docker\.sock|privileged' "$out"; then
	echo "FAIL the scanner's compose file builds, publishes a port or reaches Docker" >&2
	fail=1
fi
if docker compose version >/dev/null 2>&1; then
	docker compose -p check --env-file /dev/null -f "$out" --profile scanner --profile openvas config --quiet || fail=1
fi

# An openlog that was started before the scanner's network existed is connected to it, once, under the name the scanner uses.
if docker info >/dev/null 2>&1; then
	project=openlog-scannertest-$$
	tmp=$(mktemp -d)
	net_service() { printf '  %s:\n    image: busybox:1.36\n    command: ["sleep", "300"]\n' "$1"; }
	{ echo "services:"; net_service openlog; } >"$tmp/old.yml"
	{
		cat "$tmp/old.yml"
		printf '    networks: [default, scanner]\n'
		net_service openlog-scanner
		printf '    entrypoint: ["true"]\n    profiles: [scanner]\n    networks: [scanner]\nnetworks:\n  scanner: {}\n'
	} >"$tmp/new.yml"
	# shellcheck disable=SC2329 # called by join_scanner_network
	dc() { docker compose -p "$project" -f "$tmp/new.yml" "$@"; }
	# shellcheck disable=SC2329
	log() { :; }
	# shellcheck disable=SC2329
	die() {
		echo "FAIL $*" >&2
		exit 1
	}
	trap 'rm -f "$out"; dc --profile scanner down -t 0 >/dev/null 2>&1; rm -rf "$tmp"' EXIT
	docker compose -p "$project" -f "$tmp/old.yml" up -d >/dev/null 2>&1
	before=$(docker ps -q --filter "label=com.docker.compose.project=$project")
	join_scanner_network
	join_scanner_network # again: nothing to do
	expect "same container" "$(docker ps -q --filter "label=com.docker.compose.project=$project")" "$before"
	# ping and not nslookup: busybox's fails when any of its queries does, such as the one with the search domain of the machine.
	if ! out_ping=$(docker run --rm --network "${project}_scanner" busybox:1.36 ping -c 1 -W 5 openlog 2>&1); then
		echo "FAIL the scanner's network does not know openlog: $out_ping" >&2
		fail=1
	fi
fi

[ "$fail" = 0 ] && echo "OK: install-server.sh scanner helpers"
exit "$fail"
