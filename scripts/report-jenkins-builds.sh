#!/bin/sh
# Tells openlog what Jenkins built, for all jobs at once (docs/guide/program-origin.md). No pipeline has to be changed: run it every few
# minutes on the Jenkins controller as the user of Jenkins. It reads the archived artifacts of successful builds and sends their hashes.
# openlog never connects to Jenkins.
#
#   OPENLOG_BUILD_KEY=... report-jenkins-builds.sh --url https://apm.resoft.org [--home /var/lib/jenkins] [--builds 50] [--dry-run]
#
# The key needs the role "Build writer". A build is sent once; what was sent is remembered in <home>/.openlog-reported.
set -eu

url=
home=${JENKINS_HOME:-/var/lib/jenkins}
builds=50
dry=0
die() {
	echo "report-jenkins-builds: $*" >&2
	exit 1
}
while [ $# -gt 0 ]; do
	case $1 in
	--dry-run)
		dry=1
		shift
		continue
		;;
	-h | --help)
		sed -n '2,10s/^# \{0,1\}//p' "$0"
		exit 0
		;;
	esac
	[ $# -ge 2 ] || die "$1 needs a value"
	case $1 in
	--url) url=${2%/} ;;
	--home) home=${2%/} ;;
	--builds) builds=$2 ;;
	*) die "unknown option: $1" ;;
	esac
	shift 2
done
case $url in https://?* | http://?*) ;; *) die "--url must be the address of openlog" ;; esac
case $builds in "" | *[!0-9]*) die "--builds must be a number" ;; esac
[ "$dry" = 1 ] || [ -n "${OPENLOG_BUILD_KEY:-}" ] || die "OPENLOG_BUILD_KEY is not set"
[ -d "$home/jobs" ] || die "$home has no jobs; is --home the directory of Jenkins?"

sent=$home/.openlog-reported
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
[ "$dry" = 1 ] || touch "$sent"
# The key goes through a file: arguments can be read by everybody on the machine.
(umask 077 && printf 'header = "Authorization: Bearer %s"\n' "${OPENLOG_BUILD_KEY:-}" >"$tmp/curl")

json() { printf '%s' "$1" | tr -d '\000-\037' | sed 's/\\/\\\\/g; s/"/\\"/g'; }

send() { # a request with the artifacts collected so far
	[ -s "$tmp/list" ] || return 0
	printf '{"job":"%s","build":"%s"%s%s,"artifacts":[%s]}' "$(json "$job")" "$number" "$commit" "$at" "$(paste -sd, "$tmp/list")" >"$tmp/body"
	: >"$tmp/list"
	if [ "$dry" = 1 ]; then
		cat "$tmp/body"
		echo
		return 0
	fi
	curl -fsS -o /dev/null --max-time 60 -K "$tmp/curl" -H 'Content-Type: application/json' --data-binary "@$tmp/body" "$url/api/v1/security/builds"
}

failed=0
# Folders and multibranch pipelines keep their jobs deeper down.
find "$home/jobs" -type d -name builds -prune 2>/dev/null >"$tmp/dirs"
while IFS= read -r dir; do
	job=$(printf '%s' "${dir%/builds}" | sed "s|^$home/jobs/||; s|/jobs/|/|g; s|/branches/|/|g")
	find "$dir" -mindepth 1 -maxdepth 1 -name '[0-9]*' | sed 's|.*/||' | grep -E '^[0-9]+$' | sort -rn | head -n "$builds" >"$tmp/numbers" || continue
	while IFS= read -r number; do
		b=$dir/$number
		[ -d "$b/archive" ] && [ -f "$b/build.xml" ] || continue
		# The result is written when the build is over.
		grep -q '<result>SUCCESS</result>' "$b/build.xml" || continue
		[ "$dry" = 1 ] || ! grep -qxF "$job $number" "$sent" || continue
		commit=$(sed -n 's|.*<sha1>\([0-9a-f]\{40\}\)</sha1>.*|,"commit":"\1"|p' "$b/build.xml" | head -n 1)
		started=$(sed -n 's|.*<startTime>\([0-9]\{10\}\)[0-9]*</startTime>.*|\1|p' "$b/build.xml" | head -n 1)
		at=
		[ -z "$started" ] || at=,\"built_at\":\"$(date -u -d "@$started" +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || date -u -r "$started" +%Y-%m-%dT%H:%M:%SZ)\"
		: >"$tmp/list"
		ok=1
		n=0
		find "$b/archive" -type f >"$tmp/files"
		while IFS= read -r f; do
			sum=$(sha256sum "$f") || {
				ok=0
				break
			}
			printf '{"path":"%s","sha256":"%s"}\n' "$(json "${f#"$b"/archive/}")" "$(printf '%s' "${sum#\\}" | cut -d ' ' -f 1)" >>"$tmp/list"
			n=$((n + 1))
			if [ $((n % 500)) = 0 ]; then send || { # at most 1000 in one request
				ok=0
				break
			}; fi
		done <"$tmp/files"
		if [ "$ok" = 1 ] && send; then
			[ "$dry" = 1 ] || printf '%s %s\n' "$job" "$number" >>"$sent"
		else
			echo "report-jenkins-builds: $job #$number was not reported; it is tried again next time" >&2
			failed=1
		fi
	done <"$tmp/numbers"
done <"$tmp/dirs"
exit $failed
