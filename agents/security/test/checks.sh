#!/usr/bin/env bash
# The checks of how a host is set up (docs/contracts/security-sensor.md §10) on real installations, in throwaway containers that run systemd and Docker.
#
#   agents/security/test/checks.sh IMAGE    IMAGE: ubuntu:22.04, ubuntu:24.04, debian:12
#
# 1. An ordinary installation: OpenSSH, sudo, cron, PostgreSQL, Redis, MariaDB and Docker from the distribution, and official images the way their pages
#    say, with a password and on 127.0.0.1, or not published. Nothing may be reported, and every check has to run.
# 2. Each thing that is wrong, one by one. Each has to be reported.
# 3. All of it put right. Nothing may be left.
#
# The checks run as the packaged service does: its user, its capabilities and its sandbox.
#
# Takes about 15 minutes: a program has to run for 10 minutes before the secrets in its arguments count. The container shares the kernel of this machine, so kernel
# modules are covered by unit tests only.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
image=${1:?image}
work=${OPENLOG_CHECKTEST_DIR:-${TMPDIR:-/tmp}/openlog-checktest}
name=${OPENLOG_CHECKTEST_NAME:-olp-checks}-$(echo "$image" | tr ':/.' '---')
images="redis:7.4-alpine postgres:16-alpine mariadb:11.4 mongo:8.0 nginx:alpine prom/prometheus:v3.1.0"
mkdir -p "$work"
arch=$(docker version --format '{{.Server.Arch}}')
failed=0

(cd "$here/.." && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -o "$work/openlog-security-agent" ./cmd/openlog-security-agent)
for i in $images; do docker image inspect "$i" >/dev/null 2>&1 || docker pull -q "$i"; done
# shellcheck disable=SC2086 # one word each
[ -s "$work/images.tar" ] || docker save -o "$work/images.tar" $images

# An anonymous volume, because overlayfs cannot hold the writable layers of containers of its own. --rm removes it with the container.
docker run -d --rm --name "$name" --hostname "$name" --privileged --cgroupns private --tmpfs /run --tmpfs /tmp -v /var/lib/docker -v /var/lib/containerd \
	-v "$work:/work:ro" -v "$here:/test:ro" -v "$here/../packaging:/packaging:ro" "$image" bash /test/checks-inside.sh boot >/dev/null
trap 'docker stop -t 10 "$name" >/dev/null || true' EXIT
for _ in $(seq 300); do docker exec "$name" systemctl is-active -q multi-user.target >/dev/null 2>&1 && break; sleep 2; done

inside() { docker exec "$name" bash /test/checks-inside.sh "$@"; }
# found: one line "state | object" per item; lines that begin with ! are checks that did not run.
found() { inside run; }

inside ordinary
echo "--- $image: an ordinary installation"
inside notes
clean=$(found)
if [ -n "$clean" ]; then echo "FAIL  reported:"; echo "$clean"; failed=1; else echo "ok    nothing is reported, and every check ran"; fi

inside wrong
echo "--- waiting for what has to be old enough"
sleep 620
got=$(found)
while read -r state object; do
	if grep -qF "$state | $object" <<<"$got"; then echo "ok    $state | $object"; else echo "FAIL  not reported: $state | $object"; failed=1; fi
done < <(inside expected)
echo "--- everything that was reported"
echo "$got"
if grep -q "do-not-print" <<<"$(docker exec "$name" cat /var/lib/openlog-security-agent/last.json)"; then echo "FAIL  a secret was printed"; failed=1; else echo "ok    no secret in the output"; fi

inside right
left=$(found)
if [ -n "$left" ]; then echo "FAIL  left after it was put right:"; echo "$left"; failed=1; else echo "ok    nothing is left after it was put right"; fi
exit $failed
