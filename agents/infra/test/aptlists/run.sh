#!/usr/bin/env bash
# What the agent says of the packages of a real Ubuntu 24.04 and Debian 12, next to what apt says and does (D-182). Each runs in a
# container, with a repository of tiny packages that has the cases in which installing the fixed version does nothing:
#
#   libglapi-mesa   no longer built: the source is newer in the repository, and the package stays as it was
#   heldpkg         on hold
#   phasedpkg       a phased update that reached nobody yet
#   behind          the repository has nothing newer
#   fromports       newer only in backports
#
#   agents/infra/test/aptlists/run.sh [image ...]
set -euo pipefail

cd "$(dirname "$0")/../.."
images=("$@")
[ ${#images[@]} -gt 0 ] || images=(ubuntu:24.04 debian:12)
work=$(mktemp -d)
name=openlog-aptlists-$$
trap 'docker rm -f "$name" >/dev/null 2>&1 || true; rm -rf "$work"' EXIT

for image in "${images[@]}"; do
	echo "== $image"
	docker rm -f "$name" >/dev/null 2>&1 || true
	docker run -d --name "$name" "$image" sleep 3600 >/dev/null
	arch=$(docker exec "$name" dpkg --print-architecture)
	GOOS=linux GOARCH=$arch CGO_ENABLED=0 go test -c -tags apt -o "$work/inventory.test" ./internal/inventory
	docker cp -q test/aptlists/scenario.sh "$name:/scenario.sh"
	docker cp -q "$work/inventory.test" "$name:/inventory.test"
	docker exec "$name" sh /scenario.sh
done
echo "ok"
