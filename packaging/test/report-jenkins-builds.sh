#!/bin/sh
# Checks scripts/report-jenkins-builds.sh against a directory laid out like the one of Jenkins and a server that records what it is sent.
#
#   packaging/test/report-jenkins-builds.sh        (needs python3 and curl)
set -eu

repo=$(cd "$(dirname "$0")/../.." && pwd)
tmp=$(mktemp -d)
pid=
trap '[ -z "$pid" ] || { kill "$pid"; wait "$pid"; } 2>/dev/null || true; rm -rf "$tmp"' EXIT
fail() {
	echo "FAIL $*" >&2
	exit 1
}
build() { # job-directory number result
	b=$tmp/home/jobs/$1/builds/$2
	mkdir -p "$b/archive/dist"
	printf '<flow-build>\n  <actions><sha1>0123456789abcdef0123456789abcdef01234567</sha1></actions>\n  <startTime>1798828544839</startTime>\n  <result>%s</result>\n</flow-build>\n' "$3" >"$b/build.xml"
	printf '%s %s' "$1" "$2" >"$b/archive/dist/a \"quoted\" name"
}
build shop 1 SUCCESS
build shop 2 FAILURE
build team/jobs/api/branches/main 7 SUCCESS
mkdir -p "$tmp/home/jobs/empty/builds/3"
echo 7 >"$tmp/home/jobs/shop/builds/lastSuccessfulBuild"

cat >"$tmp/server.py" <<'PY'
import http.server, json, os, sys
class H(http.server.BaseHTTPRequestHandler):
    def do_POST(s):
        body = s.rfile.read(int(s.headers["Content-Length"]))
        down = os.path.exists(sys.argv[1] + "/down")
        if not down:
            open(sys.argv[1] + "/got", "a").write(s.path + " " + s.headers["Authorization"] + " " + json.dumps(json.loads(body), sort_keys=True) + "\n")
        s.send_response(503 if down else 200); s.end_headers()
    def log_message(s, *a): pass
srv = http.server.HTTPServer(("127.0.0.1", 0), H)
open(sys.argv[1] + "/port", "w").write(str(srv.server_port))
srv.serve_forever()
PY
python3 "$tmp/server.py" "$tmp" &
pid=$!
i=0
until [ -s "$tmp/port" ]; do
	i=$((i + 1))
	[ $i -lt 50 ] || fail "no server"
	sleep 0.1
done
run() { OPENLOG_BUILD_KEY=ola_test sh "$repo/scripts/report-jenkins-builds.sh" --home "$tmp/home" --url "http://127.0.0.1:$(cat "$tmp/port")"; }

: >"$tmp/down"
! run 2>/dev/null || fail "a server that refuses was no error"
rm "$tmp/down"
run
[ "$(wc -l <"$tmp/got" | tr -d ' ')" = 2 ] || fail "$(cat "$tmp/got")"
want=$(sha256sum "$tmp/home/jobs/shop/builds/1/archive/dist/a \"quoted\" name" | sed 's/^\\//' | cut -d ' ' -f 1)
grep -q "^/api/v1/security/builds Bearer ola_test .*$want.*\"build\": \"1\".*\"commit\": \"0123456789abcdef0123456789abcdef01234567\", \"job\": \"shop\"" "$tmp/got" || fail "$(cat "$tmp/got")"
grep -q '"build": "7".*"job": "team/api/main"' "$tmp/got" || fail "$(cat "$tmp/got")"
run
[ "$(wc -l <"$tmp/got" | tr -d ' ')" = 2 ] || fail "a build was sent twice"
echo "ok"
