#!/bin/sh
# The whole circle of an encrypted backup (docs/operations/server-health.md#backups) inside a privileged docker:dind container:
# install with --encrypt-backups, back up and test the restore, lose the server, restore on an empty one, sign in, and read a secret that was
# stored encrypted. Then the same with an unencrypted backup, and the steps of docs/operations/upgrading.md section 5 on a running server.
#
#   packaging/test/backup-restore.sh IMAGE VERSION
#
# IMAGE is a local openlog image built with -X …/version.Version=VERSION. Needs internet access for the other images.
#
# Checks run inside the container are single-quoted on purpose (they expand there).
# shellcheck disable=SC2016
set -eu

image=${1:?image}
version=${2:?version}
repo=$(cd "$(dirname "$0")/../.." && pwd)
name=${OPENLOG_TEST_NAME:-openlog-backuptest-$$}
DIND_IMAGE=${DIND_IMAGE:-docker:28-dind}
password=$(od -An -tx1 -N12 /dev/urandom | tr -d ' \n')

cleanup() { [ -n "${KEEP:-}" ] || docker rm -fv "$name" >/dev/null 2>&1 || true; }
trap cleanup EXIT INT TERM
say() { printf '\n=== %s\n' "$*"; }
install() {
	docker exec -e OPENLOG_IMAGE_REPO=127.0.0.1:5000/openlog -w /root "$name" sh /repo/scripts/install-server.sh \
		--bundle-url http://127.0.0.1:8099/bundle.tar.gz --updater notify "$@"
}

helpers='set -eu
D=/opt/openlog-server
dc() { docker compose -p openlog -f $D/docker-compose.yml --env-file $D/.env "$@"; }
fail() { echo "FAILED: $*" >&2; exit 1; }
J="Content-Type: application/json"
login() {
	curl -fsS -o /root/me -c /root/jar -H "$J" -d "{\"email\":\"admin@example.com\",\"password\":\"$PASSWORD\"}" http://127.0.0.1:8080/api/v1/auth/login || fail "sign-in"
	jq -r .csrf_token /root/me >/root/csrf
	echo "signed in"
}
api() { # method path [body]
	curl -sS -b /root/jar -X "$1" -H "$J" -H "X-CSRF-Token: $(cat /root/csrf)" -w "\n%{http_code}" ${3:+-d "$3"} "http://127.0.0.1:8080/api/v1$2" >/root/answer
	code=$(tail -n 1 /root/answer); sed -i "\$d" /root/answer
	case $code in 2*) ;; *) fail "$1 $2: $code $(cat /root/answer)" ;; esac
	cat /root/answer
}
field() { jq -r "$1" /root/answer; }
# The address of the heartbeat is stored encrypted with OPENLOG_SECRETS_KEY; only who can decrypt it can request it.
secret_works() {
	: >/root/pings
	api POST /installation/heartbeat/test "{}" >/dev/null
	[ "$(field .ok)" = true ] || fail "the stored secret cannot be used: $(cat /root/answer)"
	grep -q "/ping/stored-secret" /root/pings || fail "nobody requested the stored address"
	echo "the stored secret can be decrypted"
}
backup_and_test() {
	i=0
	until api GET /installation/settings >/dev/null && [ "$(field .backup.available)" = true ]; do i=$((i + 1)); [ $i -lt 60 ] || fail "no updater"; sleep 2; done
	i=0
	until api GET /installation/settings >/dev/null && [ "$(field ".backup.restore_test.last_attempt_at")" != null ]; do i=$((i + 1)); [ $i -lt 120 ] || fail "the first backup was not tested"; sleep 2; done
	before=$(field .backup.last_file)
	sleep 31 # one request in 30 s
	api POST /installation/backup/test >/dev/null
	i=0
	while :; do
		api GET /installation/settings >/dev/null
		case $(field .backup.last_request.state) in done) break ;; failed | expired) fail "$(field .backup.last_request.message)" ;; esac
		i=$((i + 1)); [ $i -lt 150 ] || fail "the restore test takes too long"; sleep 2
	done
	field .backup.last_request.message
	FILE=$(field .backup.last_file)
	[ "$FILE" != "$before" ] || fail "no new backup"
	[ "$(field .backup.restore_test.warning)$(field .backup.encryption_warning)" = "" ] || fail "$(cat /root/answer)"
	[ -z "$(docker ps -aq --filter label=org.openlog.restore-test)" ] || fail "the container of the test is still there"
}
lose_everything() {
	dc --profile updater down -v --remove-orphans >/dev/null 2>&1
	rm -rf $D
	[ -z "$(docker volume ls -q --filter label=com.docker.compose.project=openlog)$(docker ps -aq --filter label=com.docker.compose.project=openlog)" ] || fail "something is left"
	echo "nothing is left"
}
'
run() { docker exec -e PASSWORD="$password" -e VERSION="$version" "$name" sh -c "$helpers $1"; }

say "starting $DIND_IMAGE"
docker run -d --privileged --name "$name" -v "$repo:/repo:ro" "$DIND_IMAGE" >/dev/null
i=0
until docker exec "$name" docker info >/dev/null 2>&1; do
	i=$((i + 1))
	[ $i -lt 60 ] || exit 1
	sleep 1
done
docker exec "$name" apk add --no-cache -q curl jq python3 sudo >/dev/null
docker save "$image" | docker exec -i "$name" docker load -q >/dev/null
run 'docker run -d --name registry -p 127.0.0.1:5000:5000 registry:2 >/dev/null 2>&1; sleep 3
docker tag '"$image"' 127.0.0.1:5000/openlog:$VERSION; docker push -q 127.0.0.1:5000/openlog:$VERSION; docker rmi -f '"$image"' >/dev/null
mkdir -p /srv/www/deploy; cp -R /repo/deploy/compose /srv/www/deploy/; cd /srv/www; rm -rf deploy/compose/.env deploy/compose/backups deploy/compose/releases; tar -czf bundle.tar.gz deploy'
docker exec -d "$name" sh -c 'cd /srv/www && python3 -m http.server 8099 2>/root/pings.raw'
docker exec -d "$name" sh -c 'python3 -c "
import http.server
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(s):
        open(\"/root/pings\",\"a\").write(s.path+\"\n\"); s.send_response(200); s.end_headers()
    def log_message(s,*a): pass
http.server.HTTPServer((\"0.0.0.0\",8098),H).serve_forever()"'

say "install with --encrypt-backups"
install --version "$version" --email admin@example.com --password "$password" --encrypt-backups | docker exec -i "$name" sh -c 'cat >/root/summary'
run 'grep -E "^(# public key|AGE-SECRET-KEY-)" /root/summary >/root/key.txt; [ "$(wc -l </root/key.txt)" = 2 ] || { cat /root/summary; fail "no key in the summary"; }
chmod 600 /root/key.txt; sed -i "/AGE-SECRET-KEY-/d" /root/summary
login
gw=$(docker network inspect openlog_default --format "{{(index .IPAM.Config 0).Gateway}}")
api PATCH /installation/settings "{\"heartbeat_url\":\"http://$gw:8098/ping/stored-secret\"}" >/dev/null
api GET /installation/settings >/dev/null
[ "$(field ".backup.recipients[0]")" = "$(sed -n "s/^# public key: //p" /root/key.txt)" ] || fail "the public key is not set"
secret_works'

say "back up, and test the restore"
run 'backup_and_test
case $FILE in *.dump.age) ;; *) fail "$FILE is not encrypted" ;; esac
ls -l $D/backups
# The private key is not in the installation, the database or the logs, and no backup shows what it holds.
secret=$(sed -n "s/^OPENLOG_SECRETS_KEY=//p" $D/.env)
key=$(grep ^AGE-SECRET-KEY- /root/key.txt)
! grep -rqsF "$key" $D /var/lib/docker/volumes/*postgres* /var/lib/docker/containers || fail "the private key is on the server"
# The first backup was made before the key was set.
for f in $D/backups/daily-*.age; do ! grep -qE "PGDMP|$secret" "$f" || fail "$f can be read"; done
mkdir -p /root/offsite; cp $D/backups/${FILE%.dump.age}.* /root/offsite/; echo "$FILE" >/root/file; cp $D/.env /root/env.before'

say "the server is lost"
run lose_everything

say "restore on an empty server"
file=$(docker exec "$name" cat /root/file)
install --restore "/root/offsite/$file" --restore-key /root/key.txt
run 'login; secret_works
grep -q "^OPENLOG_IMAGE=127.0.0.1:5000/openlog:$VERSION\$" $D/.env || fail "another version was installed"
for k in OPENLOG_SECRETS_KEY OPENLOG_POSTGRES_PASSWORD OPENLOG_BOOTSTRAP_LICENSE_KEY; do [ "$(grep "^$k=" $D/.env)" = "$(grep "^$k=" /root/env.before)" ] || fail "$k changed"; done
[ ! -e $D/.restore ] || fail "the decrypted backup was left on the disk"
[ "$(stat -c %a $D/.env)" = 600 ] || fail ".env mode"
api GET /installation/settings >/dev/null; [ "$(field ".backup.recipients | length")" = 1 ] || fail "encryption is off after the restore"'

say "a server that has an openlog is refused"
if out=$(install --restore "/root/offsite/$file" --restore-key /root/key.txt 2>&1); then
	echo "not refused" >&2
	exit 1
fi
case $out in *"empty server"*) echo refused ;; *) echo "$out" >&2 && exit 1 ;; esac

say "the same with an unencrypted backup and a saved .env"
run 'login
api PATCH /installation/settings "{\"backup\":{\"recipients\":[]}}" >/dev/null
backup_and_test
case $FILE in *.dump) ;; *) fail "$FILE is encrypted" ;; esac
ls $D/backups/${FILE%.dump}.files.age 2>/dev/null && fail "an unencrypted backup has a second file"
cp $D/backups/$FILE /root/offsite/; cp $D/.env /root/offsite/saved.env; echo "$FILE" >/root/file
lose_everything'
file=$(docker exec "$name" cat /root/file)
install --restore "/root/offsite/$file" --restore-env /root/offsite/saved.env
run 'login; secret_works'

say "go back on the same server with the commands of the documentation"
run 'cp /root/offsite/$(cat /root/file) $D/backups/restore.dump
dc exec -T postgres psql -qU openlog -d openlog -c "CREATE TABLE made_after_the_backup (x int)"
awk "/packaging\/test\/backup-restore.sh runs this block/ {p = 1; next} p && /^\`\`\`\$/ {exit} p && !/^\`\`\`/ {print}" /repo/docs/operations/upgrading.md >/root/block.sh
grep -q pg_restore /root/block.sh || fail "no commands found in the documentation"
sh -e /root/block.sh
cd $D && docker compose up -d --wait openlog >/dev/null 2>&1
[ "$(dc exec -T postgres psql -U openlog -d openlog -Atc "SELECT to_regclass('"'made_after_the_backup'"') IS NULL")" = t ] || fail "the database is not the one of the backup"
login; secret_works'

say "OK: backup, loss and restore with $version"
