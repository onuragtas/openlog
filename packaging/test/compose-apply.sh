#!/bin/sh
# openlog-updater applies what a release changes in the compose files, without a person (docs/operations/upgrading.md "Compose changes"),
# inside a privileged docker:dind container: an installation made by install-server.sh, a local registry and a local release index that is
# signed with a throwaway key.
#
#   packaging/test/compose-apply.sh IMAGE RELEASE_TOOL
#
# IMAGE is a local openlog image built with VERSION=9.9.0; the later releases are the same programs with another version in them.
# RELEASE_TOOL is a static openlog-release for linux (CGO_ENABLED=0 GOOS=linux go build ./cmd/openlog-release). Needs internet access.
#
#   9.9.1  a changed ClickHouse file, first with OPENLOG_UPDATER_COMPOSE_APPLY=off, then applied from the state that leaves behind; a new service
#   9.9.2  a memory limit and a port of ClickHouse, with the updater killed in the middle
#   9.9.3  a ClickHouse file it does not start with: undone
#   9.9.4  a port that is taken: undone
#   9.9.5  the same without the mistakes
#
# Checks run inside the container are single-quoted on purpose (they expand there).
# shellcheck disable=SC2016
set -eu

image=${1:?image}
tool=${2:?openlog-release for linux}
repo=$(cd "$(dirname "$0")/../.." && pwd)
name=${OPENLOG_TEST_NAME:-openlog-composeapplytest-$$}
DIND_IMAGE=${DIND_IMAGE:-docker:28-dind}

cleanup() { [ -n "${KEEP:-}" ] || docker rm -fv "$name" >/dev/null 2>&1 || true; }
trap cleanup EXIT INT TERM
say() { printf '\n=== %s\n' "$*"; }

helpers='set -eu
D=/opt/openlog-server
W=/srv/www
R=127.0.0.1:5000/openlog
CH=openlog-clickhouse-1
dc() { docker compose -p openlog -f $D/docker-compose.yml --env-file $D/.env "$@"; }
status() { jq -r "$1" $D/backups/updater-status.json; }
fail() { echo "FAILED: $*" >&2; status . >&2 || true; docker ps -a >&2; docker logs --tail 60 openlog-openlog-updater-1 >&2 || true; docker logs --tail 20 $CH >&2 || true; exit 1; }
ch() { docker exec $CH sh -c "clickhouse-client --user \"\$CLICKHOUSE_USER\" --password \"\$CLICKHOUSE_PASSWORD\" -q \"$1\""; }
pg() { dc exec -T postgres psql -qU openlog -d openlog -Atc "$1"; }
version() { curl -fsS http://127.0.0.1:9464/readyz | jq -r .version; }
step() { status "[.steps[]? | select(.name==\"compose-apply\")][0].status // \"none\""; }
digest() { cat /srv/digest.$1; }
# until "condition" seconds "what"
until_ok() {
	n=0
	until eval "$1" 2>/dev/null; do n=$((n + 1)); [ $n -lt "$2" ] || fail "$3"; sleep 1; done
}
# The release is installed, and the updater is through with everything that belongs to it, its own replacement included.
settled() {
	until_ok "[ \"\$(version)\" = $1 ]" 240 "$1 is not running"
	until_ok "[ \"\$(status .updater_version)\" = $1 ] && [ \"\$(status .state)\" = up_to_date ] && [ ! -e $D/.bundle-apply.json ]" 240 "the updater is not done with $1"
}
well() {
	curl -fsS -o /dev/null http://127.0.0.1:9464/readyz || fail "openlog is not ready"
	for s in postgres kafka clickhouse openlog; do [ "$(dc ps --format "{{.State}} {{.Health}}" $s)" = "running healthy" ] || fail "$s is not healthy"; done
	[ "$(ch "SELECT x FROM default.marker")" = 42 ] || fail "the data of ClickHouse is gone"
	[ "$(pg "SELECT x FROM marker")" = 42 ] || fail "the data of PostgreSQL is gone"
	# install-server.sh starts the first one by its tag.
	[ "$1" = 9.9.0 ] || [ "$(docker inspect -f "{{.Config.Image}}" openlog-openlog-1)" = "$(digest $1)" ] || fail "openlog runs $(docker inspect -f "{{.Config.Image}}" openlog-openlog-1), not the signed $(digest $1)"
	[ -z "$(docker ps -aq --filter label=dev.openlog.updater=compose)" ] || fail "a helper container is left"
	! docker image inspect docker@$(sed -n "s/.*docker.io\/library\/docker@\(sha256:[0-9a-f]*\).*/\1/p" /repo/internal/updater/composeapply.go) >/dev/null 2>&1 || fail "the image with docker compose is left"
}
notices() { status "[.notices[]?.code] | join(\",\")"; }
'
run() { docker exec "$name" sh -c "$helpers $1"; }
# release VERSION "commands that change the compose files in the current directory"
release() {
	say "release $1"
	docker exec -e V="$1" -e CHANGE="$2" "$name" sh -c "$helpers"'
mkdir -p /srv/build $W/v$V; cd /srv/build
[ -e compose ] || { cp -R /repo/deploy/compose compose; rm -rf compose/.env compose/backups compose/releases; }
(cd compose; sed -i "s/^x-openlog-compose-version: .*/x-openlog-compose-version: \"$V\"/" docker-compose.yml; eval "$CHANGE")
if [ "$V" != 9.9.0 ]; then
	[ -d bin ] || { id=$(docker create $R:9.9.0); docker cp -q $id:/usr/local/bin bin; docker rm $id >/dev/null; }
	rm -rf img; cp -R bin img
	python3 -c "
import glob, sys
for f in glob.glob(\"img/openlog-*\"):
    b = open(f, \"rb\").read(); open(f, \"wb\").write(b.replace(b\"9.9.0\", sys.argv[1].encode()))" $V
	printf "FROM $R:9.9.0\nCOPY img/ /usr/local/bin/\n" >Dockerfile; docker build -q -t $R:$V . >/dev/null
	[ "$(docker run --rm --entrypoint openlog-updater $R:$V -version | cut -d" " -f2)" = $V ] || fail "the image does not say $V"
fi
docker push -q $R:$V >/dev/null
docker inspect -f "{{range .RepoDigests}}{{println .}}{{end}}" $R:$V | grep "^$R@" >/srv/digest.$V
openlog-release archive --out $W/v$V/openlog-compose-$V.tar.gz --prefix openlog-compose-$V compose
openlog-release build-manifest --version $V --dist $W/v$V --base-url $BASE/v$V --notes-url $BASE/notes --compat min_upgrade_from=9.9.0 --image openlog=$(digest $V) >/dev/null
. /srv/release.env; export OPENLOG_RELEASE_SIGNING_KEY
openlog-release sign $W/v$V/manifest.json >/dev/null
openlog-release build-index --out $W/index.new --base-url $BASE $W/v*/manifest.json >/dev/null
openlog-release sign $W/index.new >/dev/null
mv $W/index.new.sig $W/index.json.sig; mv $W/index.new $W/index.json'
}

say "starting $DIND_IMAGE"
# The address of the inner bridge is fixed: Docker takes another one than 172.17.0.1 when the outer network has that already.
docker run -d --privileged --name "$name" -e BASE=http://10.213.77.1:8099 -v "$repo:/repo:ro" "$DIND_IMAGE" --bip=10.213.77.1/24 >/dev/null
i=0
until docker exec "$name" docker info >/dev/null 2>&1; do
	i=$((i + 1))
	[ $i -lt 60 ] || exit 1
	sleep 1
done
docker exec "$name" apk add --no-cache -q curl jq python3 >/dev/null
docker cp -q "$tool" "$name:/usr/local/bin/openlog-release"
docker save "$image" | docker exec -i "$name" docker load -q >/dev/null
run 'docker run -d --name registry -p 127.0.0.1:5000:5000 registry:2 >/dev/null 2>&1; sleep 3
docker tag '"$image"' $R:9.9.0; docker rmi '"$image"' >/dev/null
mkdir -p $W $D/releases; openlog-release keygen >/srv/release.env; sed -n "s/^OPENLOG_RELEASE_PUBLIC_KEYS=//p" /srv/release.env >$D/releases/test-keys'
docker exec -d "$name" sh -c 'cd /srv/www && exec python3 -m http.server 8099'

release 9.9.0 :
say "install 9.9.0"
install() {
	docker exec -e OPENLOG_IMAGE_REPO=127.0.0.1:5000/openlog -w /root "$name" sh /repo/scripts/install-server.sh --version 9.9.0 \
		--index-url http://10.213.77.1:8099/index.json --bundle-url http://10.213.77.1:8099/v9.9.0/openlog-compose-9.9.0.tar.gz "$@" </dev/null
}
install --email admin@example.com --password composeapplytest --updater auto --no-start >/tmp/"$name".log 2>&1 || { cat /tmp/"$name".log >&2; exit 1; }
rm -f /tmp/"$name".log
run 'set_env() { sed -i "/^#*$1=/d" $D/.env; echo "$1=$2" >>$D/.env; }
set_env OPENLOG_RELEASE_INDEX_URL $BASE/index.json
set_env OPENLOG_RELEASE_TRUSTED_KEYS_FILE /releases/test-keys
set_env OPENLOG_UPDATER_INTERVAL 10s
set_env OPENLOG_UPDATER_HEALTH_TIMEOUT 120s
set_env OPENLOG_UPDATER_COMPOSE_APPLY off'
install >/dev/null 2>&1 || { run 'fail "the installation"'; }
run 'ch "CREATE TABLE default.marker (x Int32) ENGINE = MergeTree ORDER BY x"; ch "INSERT INTO default.marker VALUES (42)"
pg "CREATE TABLE marker (x int); INSERT INTO marker VALUES (42)"
settled 9.9.0; well 9.9.0; echo "9.9.0 runs"'

release 9.9.1 'sed -i "s|^<clickhouse>|<clickhouse>\n    <max_concurrent_queries>77</max_concurrent_queries>|" clickhouse/openlog-memory.xml
sed -i "s|^  loadgen:|  openlog-extra:\n    image: busybox:1.36\n    command: [sleep, \"99999\"]\n    restart: unless-stopped\n\n  loadgen:|" docker-compose.yml'
run 'docker inspect -f "{{.Id}}" $CH >/srv/ch.id; settled 9.9.1; well 9.9.1
[ "$(notices)" = compose_changes_pending ] && [ "$(step)" = none ] || fail "switched off, notices $(notices), step $(step)"
[ "$(ch "SELECT value FROM system.server_settings WHERE name='"'max_concurrent_queries'"'")" != 77 ] || fail "applied although it is switched off"
echo "pending, as with an updater that does not apply anything"
sed -i "s/^OPENLOG_UPDATER_COMPOSE_APPLY=.*/OPENLOG_UPDATER_COMPOSE_APPLY=auto/" $D/.env
dc --profile updater up -d --no-deps openlog-updater >/dev/null 2>&1
until_ok "[ \"\$(step)\" = ok ]" 240 "the pending changes were not applied"
settled 9.9.1; well 9.9.1
[ "$(ch "SELECT value FROM system.server_settings WHERE name='"'max_concurrent_queries'"'")" = 77 ] || fail "ClickHouse does not have the new file"
[ "$(docker inspect -f "{{.Id}}" $CH)" = "$(cat /srv/ch.id)" ] || fail "ClickHouse was recreated for a mounted file"
[ "$(dc ps --format "{{.State}}" openlog-extra)" = running ] || fail "the new service does not run"
[ -z "$(docker ps -aq --filter name=loadgen --filter name=scanner)" ] || fail "a service of a profile was started"
[ -z "$(notices)" ] || fail "notices $(notices)"
echo "the changed file is in use and the new service runs"'

limit='sed -i "s|mem_limit: [$]{OPENLOG_CLICKHOUSE_MEMORY:-0}|mem_limit: 3g|; s|^      - \"127.0.0.1:[$]{CLICKHOUSE_HTTP_HOST_PORT:-8123}:8123\"|&\n      - \"127.0.0.1:19363:9363\"|" docker-compose.yml'
release 9.9.2 "$limit"
run 'until_ok "[ -e $D/.bundle-apply.json ]" 240 "the changes were not begun"
docker kill openlog-openlog-updater-1 >/dev/null; echo "updater killed in the middle"; sleep 2
[ -e $D/.bundle-apply.json ] || fail "killed too late"
docker start openlog-openlog-updater-1 >/dev/null
until_ok "[ \"\$(step)\" = ok ]" 240 "not recovered"
settled 9.9.2
well 9.9.2
[ "$(docker inspect -f "{{.HostConfig.Memory}}" $CH)" = 3221225472 ] || fail "no memory limit"
docker port $CH 9363 | grep -q 127.0.0.1:19363 || fail "no new port"
echo "the limit and the port are there, and so is the data"'

undone() {
	run 'until_ok "[ \"\$(version)\" = '"$1"' ] && [ \"\$(step)\" = failed ] && [ ! -e $D/.bundle-apply.json ]" 400 "'"$1"' was not undone"
settled '"$1"'; well '"$1"'
[ "$(notices)" = compose_apply_failed ] || fail "notices $(notices)"
[ "$(cat $D/.bundle-version)" = 9.9.2 ] || fail "the files are those of $(cat $D/.bundle-version)"
[ "$(docker inspect -f "{{.HostConfig.Memory}}" $CH)" = 3221225472 ] || fail "ClickHouse is not as before"
status ".notices[0].params.reason"
at=$(docker inspect -f "{{.State.StartedAt}}" $CH); sleep 25
[ "$(docker inspect -f "{{.State.StartedAt}}" $CH)" = "$at" ] || fail "tried again"
echo "undone, and not tried again"'
}
release 9.9.3 'cp clickhouse/openlog-memory.xml /srv/good.xml; echo "<clickhouse><broken" >clickhouse/openlog-memory.xml'
undone 9.9.3
release 9.9.4 'cp /srv/good.xml clickhouse/openlog-memory.xml; sed -i "s|127.0.0.1:19363:9363|127.0.0.1:5000:9363|" docker-compose.yml'
undone 9.9.4
release 9.9.5 'sed -i "s|127.0.0.1:5000:9363|127.0.0.1:19364:9363|" docker-compose.yml'
run 'until_ok "[ \"\$(version)\" = 9.9.5 ] && [ \"\$(step)\" = ok ]" 300 "9.9.5 was not applied"
settled 9.9.5; well 9.9.5
docker port $CH 9363 | grep -q 127.0.0.1:19364 || fail "no new port"
[ -z "$(notices)" ] || fail "notices $(notices)"'

say "OK: compose changes are applied, recovered and undone"
