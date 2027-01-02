#!/bin/sh
# Runs scripts/install-server.sh end to end inside a privileged docker:dind container (its own Docker
# daemon: no port or project collisions with stacks on the host) against a published release.
#
#   packaging/test/install-server.sh [VERSION]      (default 0.1.6; needs internet access)
#
# Checks: fresh install of VERSION (updater notify), all services healthy, owner login, .env mode 0600;
# memory limits and the admin port on loopback for a new installation; idempotent re-run (secrets unchanged, neither of them
# forced on an existing one); re-run without --version upgrades to the latest stable release
# with the updater in auto mode (secrets unchanged, login works); an explicit older --version is refused.
# The container and its volumes (images, data) are removed afterwards.
#
# Checks run inside the container are single-quoted on purpose (they expand there).
# shellcheck disable=SC2016
set -eu

version=${1:-0.1.6}
repo=$(cd "$(dirname "$0")/../.." && pwd)
name=openlog-installtest-$$
DIND_IMAGE=${DIND_IMAGE:-docker:28-dind}
password=$(od -An -tx1 -N12 /dev/urandom | tr -d ' \n')
email=admin@example.com

cleanup() { docker rm -fv "$name" >/dev/null 2>&1 || true; }
trap cleanup EXIT INT TERM

say() { printf '\n=== %s\n' "$*"; }
in_dind() { docker exec "$name" sh -c "$1"; }
install() { docker exec "$name" sh /repo/scripts/install-server.sh "$@"; }

# Shell helpers run inside the container.
# shellcheck disable=SC2016
helpers='
D=/opt/openlog-server
dc() { docker compose -p openlog -f $D/docker-compose.yml --env-file $D/.env "$@"; }
secrets() { grep -E "^(OPENLOG_SECRETS_KEY|OPENLOG_POSTGRES_PASSWORD|OPENLOG_CLICKHOUSE_PASSWORD|OPENLOG_BOOTSTRAP_LICENSE_KEY|OPENLOG_BOOTSTRAP_OWNER_PASSWORD)=" $D/.env | sha256sum | cut -c1-16; }
running_version() { wget -qO- http://127.0.0.1:9464/readyz | sed -n "s/.*\"version\":\"\([^\"]*\)\".*/\1/p"; }
check_healthy() {
	for s in postgres kafka clickhouse openlog; do
		st=$(dc ps --format "{{.State}} {{.Health}}" "$s")
		[ "$st" = "running healthy" ] || { echo "service $s: $st"; dc ps -a; exit 1; }
	done
	[ "$(dc ps -a --format "{{.State}} {{.ExitCode}}" bootstrap)" = "exited 0" ] || { echo "bootstrap did not exit 0"; exit 1; }
	[ "$(stat -c %a $D/.env)" = 600 ] || { echo ".env mode is not 0600"; exit 1; }
	echo "services healthy, .env 0600"
}
check_login() {
	wget -qO /dev/null --header "Content-Type: application/json" \
		--post-data "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}" http://127.0.0.1:8080/api/v1/auth/login ||
		{ echo "login failed"; exit 1; }
	echo "login ok"
}
'
check() { docker exec -e EMAIL="$email" -e PASSWORD="$password" -e VERSION="$version" "$name" sh -c "$helpers $1"; }

say "starting $DIND_IMAGE"
docker run -d --privileged --name "$name" -v "$repo:/repo:ro" "$DIND_IMAGE" >/dev/null
i=0
until in_dind 'docker info >/dev/null 2>&1'; do
	i=$((i + 1))
	[ $i -lt 60 ] || {
		docker logs "$name" | tail -20
		exit 1
	}
	sleep 1
done

say "fresh install of $version"
install --version "$version" --email "$email" --password "$password" --updater notify
check 'check_healthy; check_login
[ "$(running_version)" = "$VERSION" ] || { echo "running $(running_version), want $VERSION"; exit 1; }
grep -q "^OPENLOG_IMAGE=ghcr.io/onuragtas/openlog:$VERSION\$" $D/.env
grep -q "^OPENLOG_UPDATER_MODE=notify$" $D/.env
[ "$(dc ps --format "{{.State}}" openlog-updater)" = running ] || { echo "updater not running"; exit 1; }
grep -q "^OPENLOG_ADMIN_PORT=127.0.0.1:9464\$" $D/.env || { echo "the admin port of a new installation is not on loopback"; exit 1; }
# Limits on a machine below 24 GB, none above; the heap options have a space in them.
mb=$(awk "/^MemTotal:/ {print int(\$2 / 1024)}" /proc/meminfo)
if [ "$mb" -lt 24000 ]; then
	grep -q "^OPENLOG_CLICKHOUSE_MEMORY=" $D/.env && grep -q "^OPENLOG_KAFKA_HEAP_OPTS=.-Xmx" $D/.env || { echo "no memory settings for $mb MB"; exit 1; }
else
	! grep -q "^OPENLOG_CLICKHOUSE_MEMORY=" $D/.env || { echo "memory settings for $mb MB"; exit 1; }
fi
# An installation from before: no admin port in .env, and no limits.
sed -i "/^OPENLOG_ADMIN_PORT=/d; /^OPENLOG_CLICKHOUSE_MEMORY=/d" $D/.env
secrets > /tmp/secrets.1'

say "re-run is idempotent"
again=$(install --version "$version" --email "$email" --password "$password" --updater notify 2>&1) || { echo "$again"; exit 1; }
! echo "$again" | grep -q 'olk_[0-9a-f]' || { echo "the re-run prints the license key"; exit 1; }
check 'check_healthy; check_login
secrets > /tmp/secrets.2; cmp /tmp/secrets.1 /tmp/secrets.2 && echo "secrets unchanged"
grep -q "^OPENLOG_ADMIN_PORT=9464\$" $D/.env || { echo "the admin port of an existing installation changed"; exit 1; }
! grep -q "^OPENLOG_CLICKHOUSE_MEMORY=" $D/.env || { echo "limits were written to an existing installation"; exit 1; }
[ "$(running_version)" = "$VERSION" ]'

say "re-run without --version upgrades to the latest stable release (updater auto)"
install --updater auto
check 'check_healthy; check_login
secrets > /tmp/secrets.3; cmp /tmp/secrets.1 /tmp/secrets.3 && echo "secrets unchanged"
grep -q "^OPENLOG_UPDATER_MODE=auto$" $D/.env
echo "running $(running_version)"; running_version > /tmp/latest'

latest=$(docker exec "$name" cat /tmp/latest)
if [ "$latest" != "$version" ]; then
	say "explicit downgrade to $version is refused"
	err=$(install --version "$version" 2>&1) && {
		echo "downgrade was not refused" >&2
		exit 1
	}
	case $err in *"refusing to downgrade"*) echo "refused" ;; *)
		echo "$err" >&2
		exit 1
		;;
	esac
fi

say "ClickHouse is started again for a changed configuration file, and only then"
started='echo $(docker inspect -f "{{.State.StartedAt}}" openlog-clickhouse-1)'
before=$(in_dind "$started")
install >/dev/null 2>&1
[ "$(in_dind "$started")" = "$before" ] || { echo "restarted without a change"; exit 1; }
in_dind 'touch /opt/openlog-server/clickhouse/openlog-cluster.xml' # as openlog-updater leaves it: the new content, newer than the container
install >/dev/null 2>&1
check 'check_healthy; check_login'
[ "$(in_dind "$started")" != "$before" ] || { echo "not restarted for a newer file"; exit 1; }
before=$(in_dind "$started")
in_dind 'echo "<!-- old -->" >>/opt/openlog-server/clickhouse/openlog-cluster.xml'
install >/dev/null 2>&1
[ "$(in_dind "$started")" != "$before" ] || { echo "not restarted for a file it replaced"; exit 1; }

say "OK: install-server.sh $version -> $latest"
