#!/usr/bin/env bash
# openlog-reviewer in the Compose stack (docs/contracts/security-review.md §11, D-184), with a stand-in for Claude Code:
#
#   test/reviewer/run.sh [PREVIOUS_TAG]     default: the newest release tag that is an ancestor of this commit
#
# The stack starts with the compose file of the previous release and then gets the one of this commit, as install-server.sh does it; nothing
# is downloaded while nobody chose the reviewer; then it is chosen, somebody signs in through the terminal, and a finding is reviewed. In
# between the stand-in tries what the tool must not be able to do.
#
# Needs Docker and about 3 GB of memory. Uses its own compose project and ports and removes them afterwards (KEEP=1 leaves them). The real
# Claude Code is not used, and nothing is sent to Anthropic.
# Scripts in single quotes expand in the container.
# shellcheck disable=SC2016
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
project=${PROJECT:-openlog-reviewertest}
image=${OPENLOG_IMAGE:-openlog:reviewertest}
api=${API_PORT:-28480}
work=$(mktemp -d)
previous=${1:-$(git -C "$root" describe --tags --abbrev=0 --match 'v*')}
email=owner@example.com password=throwaway-password-1 csrf=

files=(-f "$work/deploy/docker-compose.yml")
dc() { docker compose -p "$project" "${files[@]}" --env-file "$work/.env" "$@"; }
cleanup() {
	[ "${KEEP:-}" = 1 ] && { echo "kept: project $project, files in $work"; return; }
	dc down -v --remove-orphans >/dev/null 2>&1 || true
	rm -rf "$work"
}
trap cleanup EXIT
say() { printf '\n=== %s\n' "$*"; }
die() { echo "FAIL: $*" >&2; dc logs --tail 40 openlog-reviewer 2>/dev/null >&2 || true; exit 1; }
req() { # METHOD PATH [JSON]
	curl -sS -b "$work/jar" -c "$work/jar" -X "$1" -H 'Content-Type: application/json' -H "X-CSRF-Token: $csrf" ${3:+-d "$3"} "http://127.0.0.1:$api/api/v1$2"
}
field() { python3 -c 'import json,sys
v=json.load(sys.stdin)
for k in sys.argv[1].split("."): v=v[int(k)] if isinstance(v,list) else v[k]
print("" if v is None else str(v).lower() if isinstance(v,bool) else v)' "$1"; }
wait_for() { # SECONDS WHAT COMMAND...
	local end=$((SECONDS + $1)) what=$2
	shift 2
	until "$@" >/dev/null 2>&1; do
		[ $SECONDS -lt $end ] || die "waited in vain: $what"
		sleep 1
	done
}
says() { case $1 in *"$2"*) ;; *) return 1 ;; esac; } # not a pipe into grep -q, which ends the program before it
problem() { req GET /security/review-settings | field own.problem; }
problem_is() { [ "$(problem)" = "$1" ]; }
inside() { dc exec -T openlog-reviewer sh -c "$1"; }

if [ -z "${OPENLOG_IMAGE:-}" ]; then
	say "building the image"
	docker build -q -t "$image" "$root"
fi
arch=$(docker image inspect "$image" --format '{{.Architecture}}')
(cd "$root" && CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "$work/fakeclaude" ./test/reviewer/fakeclaude)

say "the stack of $previous"
mkdir "$work/deploy"
git -C "$root" archive "$previous" deploy/compose | tar -x -C "$work/deploy" --strip-components=2
cat >"$work/.env" <<EOF
OPENLOG_IMAGE=$image
OPENLOG_API_PORT=127.0.0.1:$api
OPENLOG_ADMIN_PORT=127.0.0.1:$((api + 1))
OPENLOG_OTLP_HTTP_PORT=127.0.0.1:$((api + 2))
OPENLOG_OTLP_GRPC_PORT=127.0.0.1:$((api + 3))
CLICKHOUSE_HTTP_HOST_PORT=$((api + 4))
CLICKHOUSE_NATIVE_HOST_PORT=$((api + 5))
POSTGRES_HOST_PORT=$((api + 6))
KAFKA_HOST_PORT=$((api + 7))
OPENLOG_BOOTSTRAP_OWNER_EMAIL=$email
OPENLOG_BOOTSTRAP_OWNER_PASSWORD=$password
OPENLOG_COOKIE_SECURE=false
OPENLOG_UPDATE_CHECK=disabled
OPENLOG_VULN_FEED_URL=off
OPENLOG_SECRETS_KEY=$(openssl rand -base64 32)
EOF
dc config --format json | python3 -c 'import json,sys
for s in json.load(sys.stdin)["services"].values():
    for p in s.get("ports", []): assert p.get("host_ip") == "127.0.0.1" and int(p["published"]) >= 20000, p'
dc up -d --wait --wait-timeout 600
req POST /auth/login "{\"email\":\"$email\",\"password\":\"$password\"}" >"$work/login.json"
csrf=$(field csrf_token <"$work/login.json")
req GET /security/review-settings >"$work/before.json"
[ "$(field own.set_up <"$work/before.json")" = false ] || die "there is a reviewer before the installer ran"

say "the compose file of this commit, as install-server.sh brings it"
cp -R "$root/deploy/compose/." "$work/deploy/"
# The release server of Claude Code leads nowhere here: an attempt to download would be seen in the log, and the real one is not for a test.
printf 'services:\n  openlog-reviewer:\n    extra_hosts: ["downloads.claude.ai:127.0.0.1"]\n' >"$work/no-download.yml"
files+=(-f "$work/no-download.yml")
echo "OPENLOG_REVIEWER_TOKEN=$(openssl rand -hex 32)" >>"$work/.env"
dc up -d --wait --wait-timeout 600
[ "$(dc ps --format '{{.State}}' openlog-reviewer)" = running ] || die "the reviewer does not run"
wait_for 60 "the reviewer to connect" problem_is idle
echo "connected; the login from before still works"

say "nobody chose it"
sleep 45
[ -z "$(inside 'find /var/lib/openlog-reviewer -type f')" ] || die "files in its volume: $(inside 'find /var/lib/openlog-reviewer')"
container=$(dc ps -q openlog-reviewer)
inside 'awk "NR>2 {sub(/:/,\" \"); if (\$1 != \"lo\") r+=\$2} END {print r+0}" /proc/net/dev' >"$work/rx"
[ "$(cat "$work/rx")" -lt 500000 ] || die "it received $(cat "$work/rx") bytes"
inside 'for p in /proc/[0-9]*; do [ "$(tr "\0" " " <$p/cmdline)" = "/usr/local/bin/openlog-reviewer " ] && grep -E "VmRSS|RssAnon" $p/status; done; true'
! says "$(dc logs openlog-reviewer)" "Claude Code" || die "it tried to get Claude Code"
echo "nothing downloaded ($(cat "$work/rx") bytes received in all), no file written"

say "how it is shut in"
docker inspect "$container" | python3 -c 'import json,sys
c=json.load(sys.stdin)[0]; h=c["HostConfig"]
assert h["ReadonlyRootfs"] and not h["Privileged"] and h["CapDrop"]==["ALL"] and "no-new-privileges:true" in h["SecurityOpt"], h
assert c["Config"]["User"]=="10001:10001" and not h["PortBindings"], c["Config"]
assert h["Memory"]==768<<20 and h["CpuShares"]==128 and h["OomScoreAdj"]==500 and h["PidsLimit"]==256, h
m=[x for x in c["Mounts"] if x["Type"]!="tmpfs"]
assert len(m)==1 and m[0]["Destination"]=="/var/lib/openlog-reviewer", m
assert len(c["NetworkSettings"]["Networks"])==1, c["NetworkSettings"]["Networks"]
print("read-only, no capability, one volume, one network, no port, 768 MB")'
for name in postgres clickhouse kafka openlog-updater; do
	! inside "getent hosts $name" >/dev/null || die "it can look up $name"
done
[ "$(inside 'stat -c %a /var/lib/openlog-reviewer')" = 700 ] || die "the volume is open to others"

say "choosing it"
settings='{"provider":"own","enabled":true,"automatic":false,"questions":false,"model":"claude-opus-5-6","language":"en","daily_limit":20'
refused=$(req PUT /security/review-settings "$settings}")
says "$refused" "consent_version: agree" || die "without consent: $refused"
# The stand-in is there as if it had been installed.
docker exec -i "$container" sh -c 'set -e; h=/var/lib/openlog-reviewer/home; mkdir -p -m 0700 $h/.local/share/claude/versions $h/.local/bin
cat > $h/.local/share/claude/versions/2.1.999; chmod 755 $h/.local/share/claude/versions/2.1.999; ln -s $h/.local/share/claude/versions/2.1.999 $h/.local/bin/claude' <"$work/fakeclaude"
[ "$(req PUT /security/review-settings "$settings,\"consent_version\":1}" | field active)" = true ] || die "not active"
wait_for 60 "the state signed_out" problem_is signed_out
says "$(dc logs openlog-reviewer)" "cannot get Claude Code" || die "it did not look for a newer version now that it was chosen"
id=$(dc exec -T postgres psql -U openlog -d openlog -qAt -c "INSERT INTO security_findings (org_id, fingerprint, source, rule_id, kind, severity, title, subject_type, subject_id, item, status, first_seen_at, last_seen_at, opened_at)
	SELECT id, decode(md5('reviewer-test') || md5('x'), 'hex'), 'rules', 'openlog.suspicious-command', 'event', 'high', 'Suspicious command', 'host', 'h1', 'x', 'open', now(), now(), now() FROM organizations LIMIT 1 RETURNING id") ||
	die "cannot add a finding"
says "$(req POST "/security/findings/$id/reviews")" "what is missing" || die "a review was taken although nobody is signed in"

say "signing in, in a terminal"
status=$(inside 'openlog-reviewer status' 2>&1) && die "status says it is ready: $status"
says "$status" "Signed in: no" || die "$status"
printf 'code-from-the-browser\n' | dc exec -T openlog-reviewer openlog-reviewer sign-in >"$work/signin.txt" || die "$(cat "$work/signin.txt")"
says "$(cat "$work/signin.txt")" "Signed in: yes" && says "$(cat "$work/signin.txt")" "openlog does not see or store" || die "$(cat "$work/signin.txt")"
[ "$(inside 'stat -c %a /var/lib/openlog-reviewer/home/.claude/.credentials.json')" = 600 ] || die "the sign-in can be read by others"
inside 'openlog-reviewer status'
wait_for 60 "the state ready" problem_is ""
req POST /security/review-settings/test >/dev/null
tested() { [ "$(req GET /security/review-settings | field own.reviewers.0.test.ok)" = true ]; }
wait_for 60 "the test" tested

say "a review, and one by a tool that tries more than it may"
review() {
	req POST "/security/findings/$id/reviews" >/dev/null
	over() { case $(req GET "/security/findings/$id/reviews" | field reviews.0.status) in done | failed) ;; *) return 1 ;; esac; }
	wait_for 90 "the review" over
	req GET "/security/findings/$id/reviews" >"$work/reviews.json"
}
review
[ "$(field reviews.0.verdict <"$work/reviews.json")" = suspicious ] || die "$(cat "$work/reviews.json")"
[ "$(field reviews.0.checks <"$work/reviews.json")" = 2 ] || die "$(cat "$work/reviews.json")"
gateway=$(docker network inspect "${project}_reviewer" --format '{{(index .IPAM.Config 0).Gateway}}')
inside "h=/var/lib/openlog-reviewer/home; printf forbidden > \$h/behaviour; printf '%s ' openlog:8080 openlog:9464 openlog:4318 $gateway:$((api + 6)) postgres:5432 > \$h/connect; printf '%s ' /etc/x /usr/local/bin/x /root/x > \$h/write"
review
text=$(field reviews.0.reasons.0.text <"$work/reviews.json")
echo "the tool says: $text"
if says "$(dc logs openlog-reviewer)" "does not limit which ports"; then
	echo "this kernel has no limit for ports (Linux 6.7), so openlog's own ports were reachable"
	case $text in *token* | *environment* | *question* | *writing* | *postgres*) die "$text" ;; esac
else
	[ "$text" = "Worked:" ] || die "$text"
fi
says "$(dc logs openlog-reviewer)" '"tool":"Bash"' || die "the attempt is not in the log"
logs=$(dc logs openlog-reviewer openlog)
! says "$logs" "code-from-the-browser" && ! says "$logs" "$(sed -n 's/^OPENLOG_REVIEWER_TOKEN=//p' "$work/.env")" || die "a secret is in a log"

say "the reviewer is gone"
dc stop openlog-reviewer >/dev/null 2>&1
echo "openlog goes on: $(curl -fsS "http://127.0.0.1:$((api + 1))/readyz" | cut -c1-80)"
wait_for 120 "the panel to say it" problem_is no_reviewer
says "$(req POST "/security/findings/$id/reviews")" "no reviewer is connected" || die "a review was taken without a reviewer"

say "OK"
