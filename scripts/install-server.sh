#!/bin/sh
# openlog server installer: the `single` Docker Compose profile on one Linux host, running the signed
# release image with automatic updates.
#
#   curl -fsSL https://github.com/onuragtas/openlog/releases/latest/download/install-server.sh |
#     sudo sh -s -- --email you@example.com
#
# Options (environment variable in brackets):
#   --email EMAIL         owner (admin) email; prompted on a terminal   [OPENLOG_OWNER_EMAIL]
#   --password PASS       owner password, 8-256 characters; prompted on a terminal, otherwise
#                         generated and printed once                    [OPENLOG_OWNER_PASSWORD]
#   --version V           version to install (default: latest on the channel) [OPENLOG_VERSION]
#   --channel C           stable (default) or beta                      [OPENLOG_CHANNEL]
#   --dir DIR             installation directory (default /opt/openlog-server) [OPENLOG_SERVER_DIR]
#   --updater MODE        auto (default: backup, migrate, update, roll back on failure),
#                         notify (report new versions only) or off      [OPENLOG_UPDATER_MODE]
#   --domain HOST|URL     public UI address behind your TLS reverse proxy, e.g. openlog.example.com
#                         (https assumed: Secure session cookie); http://HOST keeps plain HTTP. With the UI
#                         port on the loopback interface it also sets OPENLOG_API_TRUSTED_PROXIES
#   --cors-origins LIST   browser OTLP origins for ingest :4318, e.g. https://app.example.com
#   --project NAME        docker compose project (default openlog)
#   --index-url URL       release index                                 [OPENLOG_RELEASE_INDEX_URL]
#   --bundle-url URL      tar.gz with the compose files: openlog-compose-<v>/ or deploy/compose/ (default: the release
#                         asset openlog-compose-<v>.tar.gz, sha256 checked against manifest.json; releases without
#                         it: the GitHub source archive of v<version>)
#   --install-docker      install Docker Engine with https://get.docker.com when it is missing
#   --no-start            write the files, do not pull or start anything
#
# Backups (docs/operations/server-health.md#backups):
#   --encrypt-backups     make a key pair, encrypt the backups from now on and print the private key once; can be added later
#   --backup-key KEY      encrypt the backups for your own public key (age1...)
#   --restore FILE        set up this empty server from a backup (daily-*.dump.age with its .files.age beside it, or an older *.dump)
#   --restore-key FILE    the private key, for an encrypted backup
#   --restore-env FILE    your copy of .env, for a backup that is not encrypted
#
# Security scanner (docs/operations/scanner.md): the console shows these commands under Security -> Scanner. They touch the scanner only,
# and can be run again: with the same code, to update the scanner's image, or to add OpenVAS.
#   --scanner             set up or update the scanner of the installation in --dir
#   --scanner-code CODE   one-time code from the console, which the scanner exchanges for its own API key (implies --scanner)
#   --openvas             also run OpenVAS, for network scans (implies --scanner); needs about 7 GB more memory free
#   --api-url URL         this machine does not run openlog: its address; files go to /opt/openlog-scanner (implies --scanner)
#   --ignore-memory       start OpenVAS on a machine with less memory than it should have
#
# Re-running is safe: .env (secrets, passwords, license key) is kept, missing settings are added,
# the compose files are replaced by those of the requested/latest version and the stack is updated.
# A running version newer than the requested one is kept (an explicit older --version is refused).
#
# Trust model: this bootstrap relies on HTTPS (GitHub). Later updates are applied by openlog-updater,
# which verifies the Ed25519-signed release manifest (docs/operations/upgrading.md).
set -eu

GITHUB=https://github.com/onuragtas/openlog
# Another registry that holds the same images, such as a mirror.
IMAGE_REPO=${OPENLOG_IMAGE_REPO:-ghcr.io/onuragtas/openlog}

email=${OPENLOG_OWNER_EMAIL:-}
password=${OPENLOG_OWNER_PASSWORD:-}
version=${OPENLOG_VERSION:-}
channel=${OPENLOG_CHANNEL:-}
dir=${OPENLOG_SERVER_DIR:-/opt/openlog-server}
updater=${OPENLOG_UPDATER_MODE:-}
domain=
cors=
cors_set=0
project=openlog
index_url=${OPENLOG_RELEASE_INDEX_URL:-$GITHUB/releases/latest/download/index.json}
bundle_url=
install_docker=0
scanner=0
scanner_code=
openvas=0
api_url=
ignore_memory=0
project_set=0
dir_set=0
[ -z "${OPENLOG_SERVER_DIR:-}" ] || dir_set=1
start=1
encrypt_backups=0
backup_key=
backup_key_file=
restore=
restore_key=
restore_env=
restore_dir=
restore_pending=0
password_generated=0
tmpdir=

log() { printf 'openlog-install-server: %s\n' "$*" >&2; }
warn() { log "WARNING: $*"; }
die() {
	log "error: $*"
	exit 1
}
usage() { sed -n '2,49s/^# \{0,1\}//p' "$0" 2>/dev/null | grep . || echo "see $GITHUB#install-on-a-server-docker-compose-single-machine"; }

cleanup() {
	[ -z "$tmpdir" ] || rm -rf "$tmpdir"
	[ -z "$restore_dir" ] || rm -rf "$restore_dir"
	[ "$restore_pending" = 0 ] || rm -f "$env_file" # so that it can be tried again
	stty echo 2>/dev/null </dev/tty || true
}
trap cleanup EXIT
trap 'exit 130' INT TERM

while [ $# -gt 0 ]; do
	case $1 in
	-h | --help)
		usage
		exit 0
		;;
	--install-docker)
		install_docker=1
		shift
		continue
		;;
	--no-start)
		start=0
		shift
		continue
		;;
	--encrypt-backups)
		encrypt_backups=1
		shift
		continue
		;;
	--scanner)
		scanner=1
		shift
		continue
		;;
	--openvas)
		scanner=1
		openvas=1
		shift
		continue
		;;
	--ignore-memory)
		ignore_memory=1
		shift
		continue
		;;
	--*=*)
		opt=${1%%=*}
		val=${1#*=}
		shift
		;;
	--*)
		opt=$1
		[ $# -ge 2 ] || die "$opt needs a value"
		val=$2
		shift 2
		;;
	*) die "unknown argument: $1 (see --help)" ;;
	esac
	case $opt in
	--email) email=$val ;;
	--password) password=$val ;;
	--version) version=$val ;;
	--channel) channel=$val ;;
	--dir) dir=$val dir_set=1 ;;
	--updater) updater=$val ;;
	--domain) domain=$val ;;
	--cors-origins)
		cors=$val
		cors_set=1
		;;
	--project) project=$val project_set=1 ;;
	--scanner-code) scanner=1 scanner_code=$val ;;
	--api-url) scanner=1 api_url=${val%/} ;;
	--backup-key) encrypt_backups=1 backup_key=$val ;;
	--restore) restore=$val ;;
	--restore-key) restore_key=$val ;;
	--restore-env) restore_env=$val ;;
	--index-url) index_url=$val ;;
	--bundle-url) bundle_url=$val ;;
	*) die "unknown option: $opt (see --help)" ;;
	esac
done

# --- validation ---------------------------------------------------------------------------------
nl='
'
# A backup is restored with the version that made it, which is in its name; openlog-updater or a re-run then updates.
if [ -n "$restore" ]; then
	[ "$start" = 1 ] && [ "$scanner" = 0 ] || die "--restore cannot be used with --no-start or --scanner"
	[ -f "$restore" ] || die "--restore: $restore does not exist"
	case ${restore##*/} in
	*.dump.age)
		[ -f "$restore_key" ] || die "--restore: the backup is encrypted; give the file with the private key (--restore-key FILE)"
		[ -f "${restore%.dump.age}.files.age" ] || die "--restore: ${restore##*/} needs its second file beside it, which has .files.age instead of .dump.age and holds .env"
		;;
	*.dump) [ -f "$restore_env" ] || die "--restore: an unencrypted backup has no .env in it; give your copy of the file (--restore-env FILE). Without one, install openlog anew and follow docs/operations/upgrading.md, section 5" ;;
	*) die "--restore: $restore is not a backup of openlog (daily-*.dump.age or *.dump)" ;;
	esac
	if [ -z "$version" ]; then
		version=$(printf '%s' "${restore##*/}" | sed -n 's/^[a-z]*-[0-9]\{8\}T[0-9]\{6\}Z-\(.*\)\.dump\(\.age\)\{0,1\}$/\1/p')
		[ -n "$version" ] || die "--restore: the name of the file does not say which version made it; add --version V"
	fi
fi
case $backup_key in
"" | age1*) ;;
[Aa][Gg][Ee]-[Ss][Ee][Cc][Rr][Ee][Tt]*) die "--backup-key takes the public key, which begins with age1. That was the private key, and it is in the history of this shell now: make a new pair" ;;
*) die "--backup-key must begin with age1" ;;
esac
version=${version#v}
explicit_version=0
[ -z "$version" ] || explicit_version=1
if [ -n "$version" ] && ! printf '%s' "$version" | grep -Eq '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$'; then
	die "--version $version is not a SemVer version"
fi
if [ -n "$scanner_code" ] && ! printf '%s' "$scanner_code" | grep -Eq '^ole_[0-9a-f]{48}$'; then
	die "--scanner-code is not complete; copy the command from the console again (Security -> Scanner)"
fi
case $api_url in
"") ;;
*[!A-Za-z0-9.:/_~%\[\]-]*) die "--api-url contains invalid characters" ;;
https://?*) ;;
http://?*) warn "--api-url is not HTTPS: the scanner's key crosses the network unencrypted" ;;
*) die "--api-url must start with https:// or http://" ;;
esac
if [ -n "$api_url" ]; then
	[ "$dir_set" = 1 ] || dir=/opt/openlog-scanner
	[ "$project_set" = 1 ] || project=openlog-scanner
fi
if [ "$scanner" = 1 ] && [ "$start" = 0 ]; then die "--no-start cannot be used for the scanner"; fi
case $channel in "" | stable | beta) ;; *) die "--channel must be stable or beta" ;; esac
case $updater in "" | auto | notify | off) ;; *) die "--updater must be auto, notify or off" ;; esac
case $dir in /*) dir=${dir%/} ;; *) die "--dir must be an absolute path" ;; esac
printf '%s' "$project" | grep -Eq '^[a-z0-9][a-z0-9_-]*$' || die "--project must be lowercase letters, digits, - and _"
case $email in *' '* | *"'"* | *'"'* | *"$nl"*) die "--email contains invalid characters" ;; esac
case $password in *"'"* | *"$nl"*) die "--password must not contain ' or a newline" ;; esac
case $cors in *' '* | *"'"* | *'"'* | *"$nl"*) die "--cors-origins: comma-separated origins without spaces" ;; esac
public_scheme=https
case $domain in
"") ;;
http://*)
	public_scheme=http
	domain=${domain#http://}
	;;
https://*) domain=${domain#https://} ;;
esac
domain=${domain%/}
case $domain in *[!A-Za-z0-9.:-]*) die "--domain must be a host name, optionally with scheme and port" ;; esac
for u in "$index_url" "$bundle_url"; do
	case $u in
	"" | https://*) ;;
	http://*) warn "$u is not HTTPS; only use plain HTTP for local testing" ;;
	*) die "URL must start with https:// or http://: $u" ;;
	esac
done

[ "$(uname -s)" = Linux ] || die "only Linux is supported"
is_root=0
[ "$(id -u)" != 0 ] || is_root=1

# --- helpers ------------------------------------------------------------------------------------
have() { command -v "$1" >/dev/null 2>&1; }

fetch() { # url dest
	if have curl; then
		curl -fsSL --retry 3 --proto '=https,http' -o "$2" "$1" || die "download failed: $1"
	elif have wget; then
		wget -q -O "$2" "$1" || die "download failed: $1"
	else
		die "curl or wget is required"
	fi
}

try_fetch() { # url dest (fails quietly)
	if have curl; then
		curl -fsSL --retry 3 --proto '=https,http' -o "$2" "$1" 2>/dev/null
	elif have wget; then
		wget -q -O "$2" "$1" 2>/dev/null
	else
		return 1
	fi
}

sha256_of() { # file
	if have sha256sum; then
		sha256sum "$1" | cut -d' ' -f1
	elif have shasum; then
		shasum -a 256 "$1" | cut -d' ' -f1
	elif have openssl; then
		openssl dgst -sha256 "$1" | sed 's/.*= *//'
	else
		return 1
	fi
}

# port_parts VALUE DEFAULT prints "HOST PORT" ("-" = all interfaces) of an OPENLOG_*_PORT value. Compose publishes
# "${OPENLOG_API_PORT:-8080}:8080", so a value is PORT, HOST:PORT or [IPv6]:PORT.
port_parts() {
	pp_v=${1:-$2}
	case $pp_v in
	\[*\]:*)
		pp_h=${pp_v%%\]:*}
		pp_h=${pp_h#\[}
		pp_p=${pp_v##*\]:}
		;;
	*:*:*) return 1 ;;
	*:*)
		pp_h=${pp_v%:*}
		pp_p=${pp_v##*:}
		;;
	*)
		pp_h=
		pp_p=$pp_v
		;;
	esac
	case $pp_p in "" | *[!0-9]*) return 1 ;; esac
	[ "$pp_p" -ge 1 ] && [ "$pp_p" -le 65535 ] || return 1
	case $pp_h in *[!0-9A-Za-z.:-]*) return 1 ;; esac
	printf '%s %s\n' "${pp_h:--}" "$pp_p"
}

# local_host BIND_HOST prints the address local checks connect to (URL form).
local_host() {
	case $1 in
	"" | - | 0.0.0.0 | ::) printf '127.0.0.1' ;;
	*:*) printf '[%s]' "$1" ;;
	*) printf '%s' "$1" ;;
	esac
}

# is_loopback BIND_HOST: published on the loopback interface only (reachable through a local reverse proxy).
is_loopback() {
	case $1 in
	127.* | ::1 | localhost) return 0 ;;
	esac
	return 1
}

# env_port VARIABLE DEFAULT prints "HOST PORT" of a port setting in .env (HOST "-" = all interfaces); a malformed
# value stops the installer (callers: x=$(env_port ...) under set -e).
env_port() {
	ep_raw=
	[ ! -f "$env_file" ] || ep_raw=$(env_get "$1")
	port_parts "$ep_raw" "$2" || die "$1='$ep_raw' in $env_file: want PORT, HOST:PORT or [IPv6]:PORT"
}

http_get() { # url (prints the body, fails quietly)
	if have curl; then
		curl -fsS --max-time 5 "$1" 2>/dev/null
	elif have wget; then
		wget -q -T 5 -O - "$1" 2>/dev/null
	else
		return 1
	fi
}

rand_hex() { # bytes
	if have openssl; then
		openssl rand -hex "$1"
	else
		od -An -tx1 -N "$1" /dev/urandom | tr -d ' \n'
		echo
	fi
}

rand_base64() { # bytes
	if have openssl; then
		openssl rand -base64 "$1"
	elif have base64; then
		head -c "$1" /dev/urandom | base64 | tr -d '\n'
		echo
	else
		die "openssl or base64 is required to generate OPENLOG_SECRETS_KEY"
	fi
}

# semver_cmp A B prints -1, 0 or 1 following SemVer 2.0 precedence (build metadata ignored).
semver_cmp() {
	awk -v a="$1" -v b="$2" '
	function isnum(s) { return s ~ /^[0-9]+$/ }
	function cmpid(x, y) {
		if (isnum(x) && isnum(y)) {
			sub(/^0+/, "", x); sub(/^0+/, "", y)
			if (length(x) != length(y)) return length(x) < length(y) ? -1 : 1
		} else if (isnum(x)) return -1
		else if (isnum(y)) return 1
		if (x "" == y "") return 0
		return (x "" < y "") ? -1 : 1
	}
	BEGIN {
		sub(/^v/, "", a); sub(/^v/, "", b); sub(/\+.*/, "", a); sub(/\+.*/, "", b)
		pa = ""; pb = ""
		i = index(a, "-"); if (i) { pa = substr(a, i + 1); a = substr(a, 1, i - 1) }
		i = index(b, "-"); if (i) { pb = substr(b, i + 1); b = substr(b, 1, i - 1) }
		split(a, A, "."); split(b, B, ".")
		for (k = 1; k <= 3; k++) { c = cmpid(A[k], B[k]); if (c) { print c; exit } }
		if (pa == "" && pb == "") { print 0; exit }
		if (pa == "") { print 1; exit }
		if (pb == "") { print -1; exit }
		na = split(pa, PA, "."); nb = split(pb, PB, ".")
		for (k = 1; k <= na && k <= nb; k++) { c = cmpid(PA[k], PB[k]); if (c) { print c; exit } }
		print (na < nb) ? -1 : ((na > nb) ? 1 : 0)
	}'
}

json_str() { printf '%s' "$1" | sed -n "s/.*\"$2\":\"\\([^\"]*\\)\".*/\\1/p"; }

# .env access. Values are written unquoted when safe, otherwise single-quoted (literal in compose).
env_has() { grep -q "^$1=" "$env_file"; }
env_get() {
	sed -n "s/^$1=//p" "$env_file" | tail -n 1 | sed -e "s/^'\\(.*\\)'\$/\\1/" -e 's/^"\(.*\)"$/\1/'
}
env_set() { # key value
	case $2 in
	*[!A-Za-z0-9._@+/=:,*-]*) line="$1='$2'" ;;
	*) line="$1=$2" ;;
	esac
	etmp="$env_file.tmp.$$"
	(umask 077 && : >"$etmp")
	if env_has "$1"; then
		K=$1 L=$line awk 'index($0, ENVIRON["K"] "=") == 1 { if (!done) print ENVIRON["L"]; done = 1; next } { print }' "$env_file" >"$etmp"
	else
		{
			cat "$env_file"
			printf '%s\n' "$line"
		} >"$etmp"
	fi
	cat "$etmp" >"$env_file"
	rm -f "$etmp"
}

# openlog_admin runs openlog-admin of the image without an installation: no network, nothing kept.
openlog_admin() {
	docker run --rm -i --network none --user 0:0 --entrypoint /usr/local/bin/openlog-admin "$@"
}

# prepare_restore opens the backup and puts its .env in place. The dump waits in $restore_dir, readable by root only.
prepare_restore() {
	restore_image=$IMAGE_REPO:$version
	restore_dir=$dir/.restore
	rm -rf "$restore_dir"
	(umask 077 && mkdir -p "$restore_dir") || die "cannot create $restore_dir"
	if [ -n "$restore_key" ]; then
		log "opening the backup with the private key"
		docker pull -q "$restore_image" >/dev/null || die "cannot get $restore_image"
		key_path=$(cd "$(dirname "$restore_key")" && pwd)/$(basename "$restore_key")
		(umask 077 && openlog_admin -v "$key_path:/key:ro" "$restore_image" backup decrypt --key /key <"${restore%.dump.age}.files.age" >"$restore_dir/files.tar") ||
			die "the backup cannot be opened"
		tar -xf "$restore_dir/files.tar" -C "$restore_dir" .env || die "the backup holds no .env"
		(umask 077 && openlog_admin -v "$key_path:/key:ro" "$restore_image" backup decrypt --key /key <"$restore" >"$restore_dir/openlog.dump") ||
			die "the backup cannot be opened"
	else
		(umask 077 && cp "$restore_env" "$restore_dir/.env" && cp "$restore" "$restore_dir/openlog.dump") || die "cannot copy the backup to $restore_dir"
	fi
	grep -q '^OPENLOG_SECRETS_KEY=.' "$restore_dir/.env" || warn "the .env of the backup has no OPENLOG_SECRETS_KEY: stored passwords cannot be decrypted"
	restore_pending=1
	(umask 077 && cp "$restore_dir/.env" "$env_file")
	chmod 600 "$env_file"
	log "restored $env_file from the backup"
}

# restore_database fills the new, empty database. The command is the one of docs/operations/upgrading.md and of the weekly test.
restore_database() {
	log "restoring the database"
	restore_pending=0
	dc up -d --wait --wait-timeout 300 postgres || die "PostgreSQL did not start"
	tables=$(dc exec -T postgres psql -U openlog -d openlog -Atc "SELECT count(*) FROM pg_tables WHERE schemaname NOT IN ('pg_catalog', 'information_schema')" </dev/null) || die "PostgreSQL does not answer"
	[ "$tables" = 0 ] || die "the database is not empty; nothing was changed in it"
	dc exec -T postgres pg_restore -U openlog -d openlog --exit-on-error <"$restore_dir/openlog.dump" ||
		die "the restore failed. Remove what it left (docker compose -p $project -f $dir/docker-compose.yml --env-file $env_file down -v; rm $env_file) and try another backup"
	rm -rf "$restore_dir"
	log "the database is restored"
}

tty_ok() { (exec </dev/tty) 2>/dev/null; }
prompt() { # message -> answer on stdout
	printf '%s' "$1" >/dev/tty
	IFS= read -r answer </dev/tty || answer=
	printf '%s' "$answer"
}
prompt_secret() {
	printf '%s' "$1" >/dev/tty
	stty -echo 2>/dev/null </dev/tty || true
	IFS= read -r answer </dev/tty || answer=
	stty echo 2>/dev/null </dev/tty || true
	printf '\n' >/dev/tty
	printf '%s' "$answer"
}

port_in_use() { # port
	if have ss; then
		ss -Htln 2>/dev/null | awk '{print $4}' | grep -Eq "[:.]$1\$"
	elif have netstat; then
		netstat -tln 2>/dev/null | awk '{print $4}' | grep -Eq "[:.]$1\$"
	else
		return 1
	fi
}

# memory_settings MB prints the memory settings (KEY=VALUE lines) for a server with that much memory, nothing when it is large
# enough for the defaults. Below 2.5 GB ClickHouse stops accepting data under load, so a smaller server gets the 8 GB values too
# (docs/operations/server-sizing.md).
memory_settings() {
	if [ "$1" -lt 12000 ]; then
		cat <<-'EOF'
			OPENLOG_CLICKHOUSE_MEMORY=3g
			OPENLOG_CLICKHOUSE_MAX_SERVER_MEMORY=2684354560
			OPENLOG_CLICKHOUSE_MARK_CACHE=268435456
			OPENLOG_CLICKHOUSE_INDEX_CACHE=134217728
			OPENLOG_CLICKHOUSE_OLD_PARTS_LIFETIME=60
			OPENLOG_CLICKHOUSE_CLEANUP_MAX_DELAY=60
			OPENLOG_PROCESSOR_FLUSH_INTERVAL=5s
			OPENLOG_KAFKA_MEMORY=768m
			OPENLOG_KAFKA_HEAP_OPTS=-Xmx384m -Xms384m
			OPENLOG_MEMORY=1200m
			OPENLOG_GOMEMLIMIT=900MiB
			OPENLOG_POSTGRES_MEMORY=768m
			OPENLOG_QUERY_MAX_MEMORY_USAGE=1073741824
		EOF
	elif [ "$1" -lt 24000 ]; then
		cat <<-'EOF'
			OPENLOG_CLICKHOUSE_MEMORY=8g
			OPENLOG_CLICKHOUSE_MAX_SERVER_MEMORY=7516192768
			OPENLOG_CLICKHOUSE_MARK_CACHE=1073741824
			OPENLOG_CLICKHOUSE_INDEX_CACHE=536870912
			OPENLOG_KAFKA_MEMORY=1536m
			OPENLOG_KAFKA_HEAP_OPTS=-Xmx1G -Xms1G
			OPENLOG_MEMORY=2g
			OPENLOG_GOMEMLIMIT=1600MiB
			OPENLOG_POSTGRES_MEMORY=1g
		EOF
	fi
}

server_ip() {
	ip=
	if have ip; then
		ip=$(ip -4 route get 1.1.1.1 2>/dev/null | sed -n 's/.* src \([0-9.]*\).*/\1/p' | head -n 1)
	fi
	if [ -z "$ip" ] && have hostname; then
		ip=$(hostname -I 2>/dev/null | awk '{print $1}')
	fi
	printf '%s' "${ip:-<server-ip>}"
}

# --- security scanner ---------------------------------------------------------------------------
# scanner_compose FILE prints a compose file with the scanner and OpenVAS only, for a machine that does not run openlog: in the whole
# file, a plain `docker compose up` there would start Kafka and the databases.
scanner_compose() {
	awk '
	/^[a-z]/ { section = $1; keep = 0; if (section == "services:" || section == "networks:" || section == "volumes:" || section == "x-logging:") print; next }
	section == "x-logging:" && /^ / { print; next } # every service refers to it
	/^  [A-Za-z0-9_-]+:/ {
		name = $1; sub(/:.*/, "", name)
		keep = (name == "openlog-scanner" || name == "scanner" || name ~ /^scanner-/ || name ~ /^openvas/); build = 0
	}
	/^  #/ { keep = 0 }
	!keep { next }
	/^    build:/ { build = 1; next } # there are no sources here
	build && /^      / { next }
	{ build = 0; print }' "$1"
}

# scanner_image OPENLOG_IMAGE VERSION prints the scanner image of the same release: the repository with -scanner, and the tag.
scanner_image() {
	si=${1%%@*}
	case ${si##*/} in
	*:*) printf '%s-scanner:%s' "${si%:*}" "${si##*:}" ;;
	*) printf '%s-scanner:%s' "$si" "${2:-latest}" ;;
	esac
}

# image_repo IMAGE prints the repository of an image, without tag and digest. openlog's updater writes the scanner's image with its digest.
image_repo() {
	ir=${1%%@*}
	case ${ir##*/} in
	*:*) printf '%s' "${ir%:*}" ;;
	*) printf '%s' "$ir" ;;
	esac
}

# check_openvas_memory MB stops before anything was changed when the machine is too small for OpenVAS.
check_openvas_memory() {
	[ "$openvas" = 1 ] && [ -r /proc/meminfo ] || return 0
	[ -z "$(env_get OPENLOG_SCANNER_OPENVAS_URL 2>/dev/null)" ] || return 0 # it runs here already
	mem_mb=$(awk '/^MemTotal:/ {print int($2 / 1024)}' /proc/meminfo)
	[ "${mem_mb:-0}" -lt "$1" ] || return 0
	[ "$ignore_memory" = 1 ] || die "this machine has $mem_mb MB of memory; with OpenVAS plan at least $2. Nothing was changed. Use another machine, leave out --openvas, or add --ignore-memory"
	warn "$mem_mb MB of memory; with OpenVAS plan at least $2"
}

# pull_feed SERVICE VARIABLE IMAGE gets a part of the OpenVAS feed. Greenbone builds these images every day and does not keep the old ones,
# so the version this release was tested with can be gone; then the newest one is used and written to .env.
pull_feed() {
	dc --profile openvas pull --quiet "$1" </dev/null 2>"$tmpdir/pull.log" && return 0
	newest=registry.community.greenbone.net/community/$3:latest
	if [ -n "$(env_get "$2")" ] || ! docker pull --quiet "$newest" >/dev/null 2>>"$tmpdir/pull.log" </dev/null; then
		cat "$tmpdir/pull.log" >&2
		die "cannot get the image of $1"
	fi
	env_set "$2" "$newest"
	log "Greenbone no longer offers the version of $3 that openlog was tested with; using the newest ($2 in $env_file)"
}

# join_scanner_network lets the scanner reach an openlog whose container is older than the scanner's network: updates change the image of a
# container and not its networks. Connecting it does not restart it, and a container that is made anew keeps the network.
join_scanner_network() {
	c=$(docker ps -q --filter "label=com.docker.compose.project=$project" --filter "label=com.docker.compose.service=openlog" | head -n 1)
	[ -n "$c" ] || return 0 # another machine: openlog is reached by its address
	net=${project}_scanner
	docker inspect --format '{{range $n, $_ := .NetworkSettings.Networks}}{{println $n}}{{end}}' "$c" | grep -qxF "$net" && return 0
	# Compose makes the network when a container needs it for the first time.
	dc --profile scanner run --rm -T --no-deps openlog-scanner -version </dev/null >/dev/null 2>&1 || true
	docker network connect --alias openlog "$net" "$c" || die "cannot connect openlog to the network of the scanner ($net)"
	log "connected openlog to the network of the scanner"
}

# start_scanner sets up and starts the scanner in $dir. Compose commands read nothing from standard input, which may be this script.
start_scanner() {
	image=$(env_get OPENLOG_SCANNER_IMAGE)
	want=$1
	if [ -z "$image" ] || [ "$(image_repo "$image")" = "$(image_repo "$want")" ]; then
		image=$want
		env_set OPENLOG_SCANNER_IMAGE "$image"
	fi
	set -- openlog-scanner
	own_key=$(env_get OPENLOG_SCANNER_API_KEY)
	if [ -n "$scanner_code" ]; then
		[ -z "$own_key" ] || die "OPENLOG_SCANNER_API_KEY is set in $env_file and wins over a code. Remove that line to use the code, or run this without --scanner-code"
		if [ -z "$(env_get OPENLOG_SCANNER_INSTANCE)" ]; then
			name=$( (hostname 2>/dev/null || uname -n) | tr -cd 'A-Za-z0-9._-' | cut -c1-60)
			env_set OPENLOG_SCANNER_INSTANCE "${name:-scanner}"
		fi
	elif [ -z "$own_key" ] && [ -z "$(dc --profile scanner ps -aq openlog-scanner 2>/dev/null </dev/null)" ]; then
		die "no scanner is set up in $dir. Create a code in the console under Security -> Scanner and run the command it shows"
	fi
	log "getting $image"
	dc --profile scanner pull --quiet openlog-scanner </dev/null || docker image inspect "$image" >/dev/null 2>&1 || die "cannot get $image"
	join_scanner_network
	if [ -n "$scanner_code" ]; then
		# Through standard input: in the environment of a container the code would stay visible.
		printf '%s\n' "$scanner_code" | dc --profile scanner run --rm -T --no-deps openlog-scanner -enroll >&2 ||
			die "the scanner was not set up; the reason is above"
	fi
	if [ "$openvas" = 1 ] || [ "$(env_get OPENLOG_SCANNER_OPENVAS_URL)" = http://openvasd:3000 ]; then
		[ -n "$(env_get OPENLOG_SCANNER_OPENVAS_URL)" ] || env_set OPENLOG_SCANNER_OPENVAS_URL http://openvasd:3000
		for k in OPENLOG_SCANNER_OPENVAS_API_KEY OPENLOG_OPENVAS_STORAGE_KEY; do
			[ -n "$(env_get $k)" ] || env_set $k "$(rand_hex 32)"
		done
		log "getting OpenVAS (about 5 GB the first time)"
		pull_feed openvas-feed OPENLOG_OPENVAS_FEED_IMAGE vulnerability-tests
		pull_feed openvas-notus OPENLOG_OPENVAS_NOTUS_IMAGE notus-data
		dc --profile openvas pull --quiet openvas-gpg openvas-config openvas-redis openvasd </dev/null || die "cannot get the images of OpenVAS"
		set -- openlog-scanner openvasd
	fi
	dc --profile scanner --profile openvas up -d --no-build "$@" </dev/null || die "the scanner did not start"
	log "done: the scanner runs. Choose what it scans in the console under Security -> Scanner"
	log "its log: docker compose -p $project -f $dir/docker-compose.yml --env-file $env_file logs openlog-scanner"
}

# --- Docker -------------------------------------------------------------------------------------
tmpdir=$(mktemp -d)

if ! have docker; then
	if [ "$install_docker" = 1 ]; then
		[ "$is_root" = 1 ] || die "--install-docker needs root"
		log "installing Docker Engine with https://get.docker.com"
		fetch https://get.docker.com "$tmpdir/get-docker.sh"
		sh "$tmpdir/get-docker.sh" || die "Docker installation failed"
		if have systemctl; then systemctl enable --now docker >/dev/null 2>&1 || true; fi
	else
		die "Docker Engine is not installed. Install it (https://docs.docker.com/engine/install/, e.g. curl -fsSL https://get.docker.com | sudo sh) or re-run with --install-docker"
	fi
fi
docker info >/dev/null 2>&1 || {
	if [ "$is_root" = 1 ]; then
		die "the Docker daemon is not running (systemctl start docker)"
	fi
	die "cannot talk to the Docker daemon: run as root (sudo) or as a member of the docker group"
}
if ! compose_version=$(docker compose version --short 2>/dev/null); then
	if [ "$install_docker" = 1 ] && [ "$is_root" = 1 ]; then
		log "Docker Compose v2 is missing; installing Docker with https://get.docker.com"
		fetch https://get.docker.com "$tmpdir/get-docker.sh"
		sh "$tmpdir/get-docker.sh" || die "Docker installation failed"
		compose_version=$(docker compose version --short 2>/dev/null) || die "docker compose is still unavailable"
	else
		die "the Docker Compose v2 plugin is missing ('docker compose version' fails). Install docker-compose-plugin (https://docs.docker.com/compose/install/linux/) or re-run with --install-docker"
	fi
fi
case $compose_version in
v1.* | 1.*) die "Docker Compose $compose_version is too old; openlog needs Compose v2.20 or newer" ;;
esac
log "Docker $(docker version --format '{{.Server.Version}}' 2>/dev/null || echo '?'), Compose $compose_version"

mem_mb=0
if [ "$scanner" = 0 ] && [ -r /proc/meminfo ]; then
	mem_mb=$(awk '/^MemTotal:/ {print int($2 / 1024)}' /proc/meminfo)
	[ "${mem_mb:-0}" -ge 7500 ] || warn "${mem_mb} MB RAM; 8 GB is the recommended minimum (ClickHouse and Kafka are memory hungry)"
fi
docker_root=$(docker info --format '{{.DockerRootDir}}' 2>/dev/null || true)
docker_root=${docker_root:-/var/lib/docker}
if [ "$scanner" = 0 ] && [ -d "$docker_root" ]; then
	free_gb=$(df -Pk "$docker_root" 2>/dev/null | awk 'NR == 2 {print int($4 / 1048576)}')
	[ -z "$free_gb" ] || [ "$free_gb" -ge 50 ] || warn "$free_gb GB free under $docker_root; 50 GB is the recommended starting point"
fi

# --- install directory and existing state --------------------------------------------------------
if [ "$scanner" = 1 ]; then
	env_file=$dir/.env
	dc() { docker compose -p "$project" -f "$dir/docker-compose.yml" --env-file "$env_file" "$@"; }
	if [ -z "$api_url" ]; then
		if [ ! -f "$env_file" ] || [ ! -f "$dir/docker-compose.yml" ]; then
			die "there is no openlog in $dir. Add --dir DIR when it is installed elsewhere; on a machine without openlog use the command for another machine from the console"
		fi
		[ -w "$env_file" ] || die "cannot change $env_file (run as root)"
		grep -q '^  scanner-state:' "$dir/docker-compose.yml" || die "the openlog in $dir is older than this way of setting up a scanner; update openlog first"
		check_openvas_memory 15000 "16 GB on the machine that runs openlog"
		start_scanner "$(scanner_image "$(env_get OPENLOG_IMAGE)" "$(cat "$dir/.bundle-version" 2>/dev/null)")"
		exit 0
	fi
	check_openvas_memory 7500 "8 GB"
	if [ -z "$version" ]; then # the scanner belongs to the version of openlog it works for
		if have curl; then
			headers=$(curl -fsS -o /dev/null -D - --max-time 20 "$api_url/api/v1/auth/config" 2>/dev/null) || headers=
		else
			headers=$(wget -q -S -T 20 -O /dev/null "$api_url/api/v1/auth/config" 2>&1) || headers=
		fi
		version=$(printf '%s\n' "$headers" | tr -d '\r' | sed -n 's/^ *[Xx]-[Oo]penlog-[Vv]ersion: *//p' | head -n 1)
		[ -n "$version" ] || die "$api_url does not answer like openlog. Is the address right and reachable from this machine?"
		explicit_version=1
		printf '%s' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$' || die "$api_url runs openlog '$version'; pass the version of the scanner with --version"
	fi
fi
mkdir -p "$dir" 2>/dev/null || die "cannot create $dir (run as root or choose --dir)"
[ -w "$dir" ] || die "$dir is not writable (run as root or choose --dir)"
env_file=$dir/.env
if [ -n "$restore" ]; then
	[ ! -f "$env_file" ] || die "--restore is for an empty server, and there is an openlog in $dir already. To go back to a backup there: docs/operations/upgrading.md, section 5"
	[ -z "$(docker volume ls -q --filter "label=com.docker.compose.project=$project" 2>/dev/null)" ] ||
		die "--restore is for an empty server, and Docker holds data of an earlier openlog (docker volume ls). Remove it if nobody needs it, or choose --project"
fi
fresh=1
[ ! -f "$env_file" ] || fresh=0

dc() { docker compose -p "$project" -f "$dir/docker-compose.yml" --env-file "$env_file" "$@"; }

running=
[ "$scanner" = 1 ] || running=$(docker ps -q --filter "label=com.docker.compose.project=$project" 2>/dev/null | head -n 1)
# Admin port: loopback for a new installation. An existing .env without the setting was published on every interface (the former
# default), and something may be reading the metrics from elsewhere: that is written down and kept.
if [ "$scanner" = 0 ] && [ "$fresh" = 0 ] && [ -z "$(env_get OPENLOG_ADMIN_PORT)" ]; then
	env_set OPENLOG_ADMIN_PORT 9464
	log "set OPENLOG_ADMIN_PORT=9464 in $env_file to keep port 9464 as it was; 127.0.0.1:9464 publishes it on this server only"
fi
admin=$(env_port OPENLOG_ADMIN_PORT 127.0.0.1:9464)
admin_host=${admin% *}
admin_port=${admin#* }
running_version=
if [ -n "$running" ]; then
	running_version=$(json_str "$(http_get "http://$(local_host "$admin_host"):$admin_port/readyz" | tr -d ' \t\r\n')" version)
fi

# --- resolve the release ------------------------------------------------------------------------
if [ -z "$channel" ]; then
	channel=stable
	[ "$fresh" = 1 ] || channel=$(env_get OPENLOG_UPDATE_CHANNEL)
	case $channel in stable | beta) ;; *) channel=stable ;; esac
fi
if [ -z "$version" ]; then
	log "resolving the latest $channel release from $index_url"
	fetch "$index_url" "$tmpdir/index.json"
	index=$(tr -d ' \t\r\n' <"$tmpdir/index.json")
	case $index in *'"product":"openlog"'*) ;; *) die "$index_url is not an openlog release index" ;; esac
	entries=$(printf '%s' "$index" | sed -n 's/.*"stable":\[\([^]]*\)\].*/\1/p')
	if [ "$channel" = beta ]; then
		entries="$entries},$(printf '%s' "$index" | sed -n 's/.*"beta":\[\([^]]*\)\].*/\1/p')"
	fi
	for e in $(printf '%s' "$entries" | tr '}' '\n'); do
		v=$(json_str "$e" version)
		[ -n "$v" ] || continue
		if [ -z "$version" ] || [ "$(semver_cmp "$v" "$version")" = 1 ]; then version=$v; fi
	done
	[ -n "$version" ] || die "no $channel release found in $index_url"
fi
index_entries=${entries:-}
case $running_version in
"" | 0.0.0-dev*) ;;
*)
	if [ "$(semver_cmp "$running_version" "$version")" = 1 ]; then
		if [ "$explicit_version" = 1 ]; then
			die "openlog $running_version is running; refusing to downgrade to $version (database migrations are not reversible; restore a backup instead, docs/operations/upgrading.md)"
		fi
		log "openlog $running_version is running, newer than $version: keeping it"
		version=$running_version
	fi
	;;
esac
log "openlog $version, install directory $dir, compose project $project"

# --- compose bundle -----------------------------------------------------------------------------
# The release's compose files: docker-compose.yml, .env.example and the ClickHouse config it mounts. Default: the
# release asset openlog-compose-<v>.tar.gz, its sha256 checked against the release's manifest.json (openlog-updater
# later verifies the manifest signature and keeps these files at the running version). Releases without the asset:
# deploy/compose of the tag's source archive.
have tar || die "tar is required"
mkdir -p "$tmpdir/src"
compose_src=
if [ -z "$bundle_url" ]; then
	asset=openlog-compose-$version.tar.gz
	manifest_url=$GITHUB/releases/download/v$version/manifest.json
	for e in $(printf '%s' "$index_entries" | tr '}' '\n'); do
		[ "$(json_str "$e" version)" = "$version" ] || continue
		m=$(json_str "$e" manifest_url)
		[ -z "$m" ] || manifest_url=$m
	done
	asset_url=
	asset_sum=
	if try_fetch "$manifest_url" "$tmpdir/manifest.json"; then
		asset_re=$(printf '%s' "$asset" | sed 's/[.]/\\./g')
		entry=$(tr -d ' \t\r\n' <"$tmpdir/manifest.json" |
			sed -n "s|.*\"name\":\"$asset_re\",\"url\":\"\([^\"]*\)\",\"sha256\":\"\([0-9a-f]\{64\}\)\".*|\1 \2|p")
		asset_url=${entry% *}
		asset_sum=${entry#* }
	fi
	if [ -n "$asset_url" ] && [ -n "$asset_sum" ]; then
		log "downloading the compose files from $asset_url"
		fetch "$asset_url" "$tmpdir/bundle.tar.gz"
		got=$(sha256_of "$tmpdir/bundle.tar.gz") || die "sha256sum, shasum or openssl is required to verify $asset"
		[ "$got" = "$asset_sum" ] || die "$asset: sha256 $got does not match $manifest_url ($asset_sum)"
		tar -xzf "$tmpdir/bundle.tar.gz" -C "$tmpdir/src" || die "cannot extract $asset"
		[ -f "$tmpdir/src/openlog-compose-$version/docker-compose.yml" ] || die "$asset contains no openlog-compose-$version/docker-compose.yml"
		compose_src=$tmpdir/src/openlog-compose-$version
		log "compose files verified (sha256 $asset_sum from manifest.json)"
	else
		bundle_url=$GITHUB/archive/refs/tags/v$version.tar.gz
		log "release $version has no compose bundle asset; using deploy/compose of the source archive"
	fi
fi
if [ -z "$compose_src" ]; then
	log "downloading the compose files from $bundle_url"
	fetch "$bundle_url" "$tmpdir/bundle.tar.gz"
	tar -xzf "$tmpdir/bundle.tar.gz" -C "$tmpdir/src" || die "cannot extract $bundle_url"
	for f in "$tmpdir"/src/openlog-compose-*/docker-compose.yml "$tmpdir"/src/deploy/compose/docker-compose.yml "$tmpdir"/src/*/deploy/compose/docker-compose.yml; do
		if [ -f "$f" ]; then
			compose_src=${f%/docker-compose.yml}
			break
		fi
	done
	[ -n "$compose_src" ] || die "$bundle_url contains no openlog-compose-*/ or deploy/compose/ docker-compose.yml"
fi
[ -f "$compose_src/.env.example" ] || die "the compose files contain no .env.example"
if [ "$scanner" = 1 ]; then # another machine: the scanner's part of the files and its settings
	scanner_compose "$compose_src/docker-compose.yml" >"$tmpdir/scanner.yml"
	grep -q '^  scanner-state:' "$tmpdir/scanner.yml" || die "openlog $version is older than this way of setting up a scanner; update openlog first"
	cp "$tmpdir/scanner.yml" "$dir/docker-compose.yml"
	[ -f "$env_file" ] || (umask 077 && : >"$env_file")
	chmod 600 "$env_file"
	env_set OPENLOG_SCANNER_API_URL "$api_url"
	# For a plain `docker compose` in this directory.
	env_set COMPOSE_PROJECT_NAME "$project"
	if [ "$openvas" = 1 ] || [ -n "$(env_get OPENLOG_SCANNER_OPENVAS_URL)" ]; then env_set COMPOSE_PROFILES scanner,openvas; else env_set COMPOSE_PROFILES scanner; fi
	start_scanner "$IMAGE_REPO-scanner:$version"
	exit 0
fi
rm -f "$compose_src/.env"
# ClickHouse reads its configuration when it starts, and compose does not look into mounted files. The container has to be started again when a
# file is newer than it (openlog-updater put it there) or is about to change.
clickhouse_old=
clickhouse_id=$(docker ps -q --filter "label=com.docker.compose.project=$project" --filter label=com.docker.compose.service=clickhouse 2>/dev/null | head -n 1)
if [ -n "$clickhouse_id" ]; then
	started=$(docker inspect -f '{{.State.StartedAt}}' "$clickhouse_id" 2>/dev/null | sed 's/T/ /; s/[.Z].*//') || started=
	started=$(date -u -d "$started" +%s 2>/dev/null) || started=
	for f in "$compose_src"/clickhouse/*.xml; do
		old="$dir/clickhouse/${f##*/}"
		if ! cmp -s "$f" "$old"; then
			clickhouse_old=$clickhouse_id
			continue
		fi
		[ -z "$started" ] || [ "$(date -r "$old" +%s)" -le "$started" ] || clickhouse_old=$clickhouse_id
		rm -f "$f" # it keeps its time, which the next run compares
	done
fi
cp -R "$compose_src/." "$dir/"
# These files replace any compose bundle openlog-updater staged or was replacing (it would otherwise restore it).
rm -rf "$dir/.bundle-staging" "$dir/.bundle-swap.json" "$dir/.bundle-apply.json"
mkdir -p "$dir/backups" "$dir/releases"
printf '%s\n' "$version" >"$dir/.bundle-version"
if [ -f "$dir/docker-compose.override.yml" ]; then
	warn "$dir/docker-compose.override.yml is ignored: install-server.sh and openlog-updater use only docker-compose.yml and .env (put settings in .env; data exports have the volume data-exports). Move its settings to .env and remove it"
fi

# --- .env ---------------------------------------------------------------------------------------
if [ -n "$restore" ]; then
	prepare_restore
	fresh=0
fi
if [ "$fresh" = 1 ]; then
	if [ -z "$email" ]; then
		tty_ok || die "--email is required (no terminal to ask)"
		email=$(prompt "Owner (admin) email: ")
	fi
	case $email in ?*@?*.?*) ;; *) die "invalid owner email: $email" ;; esac
	if [ -z "$password" ] && tty_ok; then
		password=$(prompt_secret "Owner password (8-256 characters, empty = generate): ")
		if [ -n "$password" ]; then
			[ "$(prompt_secret "Repeat the password: ")" = "$password" ] || die "the passwords do not match"
		fi
	fi
	if [ -z "$password" ]; then
		password=$(rand_hex 12)
		password_generated=1
	fi
	case $password in *"'"* | *"$nl"*) die "the password must not contain ' or a newline" ;; esac
	if [ "${#password}" -lt 8 ] || [ "${#password}" -gt 256 ]; then die "the owner password must be 8-256 characters"; fi

	(umask 077 && cp "$dir/.env.example" "$env_file")
	chmod 600 "$env_file"
	license_key=olk_$(rand_hex 24)
	env_set OPENLOG_POSTGRES_PASSWORD "$(rand_hex 16)"
	env_set OPENLOG_CLICKHOUSE_PASSWORD "$(rand_hex 16)"
	env_set OPENLOG_CLICKHOUSE_READ_PASSWORD "$(rand_hex 16)"
	env_set OPENLOG_SECRETS_KEY "$(rand_base64 32)"
	env_set OPENLOG_BOOTSTRAP_LICENSE_KEY "$license_key"
	env_set OPENLOG_LOADGEN_KEY "$license_key"
	env_set OPENLOG_LICENSE_KEYS "$license_key=default"
	env_set OPENLOG_BOOTSTRAP_OWNER_EMAIL "$email"
	env_set OPENLOG_BOOTSTRAP_OWNER_PASSWORD "$password"
	env_set OPENLOG_UPDATE_CHECK enabled
	env_set OPENLOG_UPDATE_CHANNEL "$channel"
	env_set OPENLOG_UPDATER_MODE "${updater:-auto}"
	env_set OPENLOG_INGEST_CORS_ALLOWED_ORIGINS "$cors"
	env_set OPENLOG_ADMIN_PORT 127.0.0.1:9464
	if [ "${mem_mb:-0}" -gt 0 ]; then
		memory_settings "$mem_mb" >"$tmpdir/memory"
		while IFS= read -r l; do env_set "${l%%=*}" "${l#*=}"; done <"$tmpdir/memory"
		[ ! -s "$tmpdir/memory" ] || log "memory limits for a server with $mem_mb MB written to $env_file (docs/operations/server-sizing.md)"
	fi
	log "created $env_file (mode 0600) with generated secrets"
else
	chmod 600 "$env_file"
	log "keeping $env_file (secrets you set are never replaced)"
	[ -z "$email" ] || [ "$email" = "$(env_get OPENLOG_BOOTSTRAP_OWNER_EMAIL)" ] ||
		warn "--email is ignored: the owner already exists; add users in the UI (Settings)"
	[ -z "$password" ] || [ "$password" = "$(env_get OPENLOG_BOOTSTRAP_OWNER_PASSWORD)" ] || warn "--password is ignored: change the password in the UI (Settings -> Security)"
	# Settings added by newer releases. Credentials are never taken from the example: a missing value
	# means the compose default has been in use since the volumes were created.
	while IFS= read -r l; do
		case $l in [A-Z]*=*) ;; *) continue ;; esac
		k=${l%%=*}
		env_has "$k" && continue
		case $k in
		OPENLOG_POSTGRES_PASSWORD | OPENLOG_CLICKHOUSE_* | OPENLOG_SECRETS_KEY | OPENLOG_BOOTSTRAP_* | OPENLOG_LICENSE_KEYS | OPENLOG_LOADGEN_KEY | OPENLOG_IMAGE) continue ;;
		esac
		printf '%s\n' "$l" >>"$env_file"
		log "added $k to $env_file"
	done <"$dir/.env.example"
	# Nothing can be encrypted without a key, so a missing one is safe to generate.
	if [ -z "$(env_get OPENLOG_SECRETS_KEY)" ]; then
		env_set OPENLOG_SECRETS_KEY "$(rand_base64 32)"
		log "generated OPENLOG_SECRETS_KEY"
	fi
	# The read-only user's password is not stored in a volume (clickhouse/openlog-reader.xml reads the variable at start), so the
	# published default of older installations can be replaced; both containers are recreated below.
	case $(env_get OPENLOG_CLICKHOUSE_READ_PASSWORD) in
	"" | openlog-read)
		env_set OPENLOG_CLICKHOUSE_READ_PASSWORD "$(rand_hex 16)"
		log "generated OPENLOG_CLICKHOUSE_READ_PASSWORD (it was the published default)"
		;;
	esac
	[ -z "$updater" ] || env_set OPENLOG_UPDATER_MODE "$updater"
	[ "$cors_set" = 0 ] || env_set OPENLOG_INGEST_CORS_ALLOWED_ORIGINS "$cors"
	env_set OPENLOG_UPDATE_CHANNEL "$channel"
	# Only said, never written: this installation may hold more data than the limits allow for.
	if [ "${mem_mb:-0}" -gt 0 ] && ! env_has OPENLOG_CLICKHOUSE_MEMORY; then
		recommended=$(memory_settings "$mem_mb")
		if [ -n "$recommended" ]; then
			log "recommendation: this server has $mem_mb MB and no memory limits. ClickHouse may take 90 % of it, and when memory runs"
			log "  out the kernel picks which process ends. To set limits, add these lines to $env_file and re-run this installer:"
			printf '%s\n' "$recommended" | sed 's/^/    /' >&2
		fi
	fi
fi
env_set OPENLOG_IMAGE "$IMAGE_REPO:$version"
# openlog-reviewer proves itself to openlog with it (docs/contracts/security-review.md §11). Both containers are (re)created below.
if [ -z "$(env_get OPENLOG_REVIEWER_TOKEN)" ]; then
	env_set OPENLOG_REVIEWER_TOKEN "$(rand_hex 32)"
	log "generated OPENLOG_REVIEWER_TOKEN"
fi

ip=$(server_ip)
# Port settings may be HOST:PORT: checks connect to the bound address, URLs use the port only.
api=$(env_port OPENLOG_API_PORT 8080)
otlp=$(env_port OPENLOG_OTLP_HTTP_PORT 4318)
grpc=$(env_port OPENLOG_OTLP_GRPC_PORT 4317)
admin=$(env_port OPENLOG_ADMIN_PORT 127.0.0.1:9464)
api_host=${api% *} api_port=${api#* }
otlp_host=${otlp% *} otlp_port=${otlp#* }
grpc_host=${grpc% *} grpc_port=${grpc#* }
admin_host=${admin% *} admin_port=${admin#* }
if is_loopback "$api_host" && [ -z "$domain" ]; then
	warn "OPENLOG_API_PORT publishes the UI on $api_host only: put a reverse proxy in front and re-run with --domain"
fi
if [ -n "$domain" ]; then
	env_set OPENLOG_PUBLIC_URL "$public_scheme://$domain"
	if [ "$public_scheme" = https ]; then env_set OPENLOG_COOKIE_SECURE true; else env_set OPENLOG_COOKIE_SECURE false; fi
elif [ "$fresh" = 1 ] || ! env_has OPENLOG_PUBLIC_URL; then
	env_set OPENLOG_PUBLIC_URL "http://$ip:$api_port"
	[ "$fresh" = 0 ] || env_set OPENLOG_COOKIE_SECURE false
fi
updater=$(env_get OPENLOG_UPDATER_MODE)
updater=${updater:-notify}

# --- start --------------------------------------------------------------------------------------
if [ "$start" = 0 ]; then
	log "--no-start: files are ready in $dir"
	log "start: docker compose -p $project -f $dir/docker-compose.yml --env-file $env_file up -d --wait"
	exit 0
fi

if [ -z "$running" ]; then
	for p in "$grpc_port" "$otlp_port" "$api_port" "$admin_port"; do
		! port_in_use "$p" || warn "port $p is already in use; set it in $env_file (OPENLOG_*_PORT) if the start fails"
	done
fi

log "pulling images"
dc --profile updater pull --quiet || die "docker compose pull failed"
[ -z "$restore" ] || restore_database
log "starting (first start: 1-3 minutes)"
dc up -d --wait --wait-timeout 600 || {
	dc ps -a >&2 || true
	die "the stack did not become healthy; logs: docker compose -p $project -f $dir/docker-compose.yml logs openlog bootstrap"
}
if [ -n "$clickhouse_old" ] && [ -n "$(docker ps -q --no-trunc --filter "id=$clickhouse_old")" ]; then
	log "restarting ClickHouse, whose configuration changed (agents keep what they collect meanwhile)"
	dc restart clickhouse || die "ClickHouse did not restart"
	dc up -d --wait --wait-timeout 600 || die "ClickHouse did not become healthy; logs: docker compose -p $project -f $dir/docker-compose.yml logs clickhouse"
fi
if [ "$updater" = off ]; then
	dc --profile updater rm -sf openlog-updater >/dev/null 2>&1 || true
	warn "the daily PostgreSQL backup is made by openlog-updater, which does not run with --updater off: make your own (docs/operations/server-health.md)"
else
	dc --profile updater up -d --wait --wait-timeout 120 openlog-updater || die "openlog-updater did not start"
fi

# Behind a proxy every request comes from the proxy's address until openlog is told to believe its X-Forwarded-For: sign-in limits and
# the addresses in the audit log are then wrong. A proxy on this server reaches a published port through the gateway of the
# compose network. That is safe to trust only while nobody else can: with the port on the loopback interface. An address set by hand stays.
if [ -n "$domain" ] && [ -z "$(env_get OPENLOG_API_TRUSTED_PROXIES)" ]; then
	gateway=
	if is_loopback "$api_host"; then
		gateway=$(docker network inspect "${project}_default" --format '{{range .IPAM.Config}}{{.Gateway}} {{end}}' 2>/dev/null | tr -s ' ' ',' | sed 's/^,*//; s/,*$//') || gateway=
	fi
	case $gateway in
	"" | *[!0-9A-Fa-f:.,]*)
		warn "set OPENLOG_API_TRUSTED_PROXIES in $env_file to the address your reverse proxy connects from, or bind the UI to this server (OPENLOG_API_PORT=127.0.0.1:$api_port) and re-run with --domain"
		;;
	*)
		env_set OPENLOG_API_TRUSTED_PROXIES "$gateway"
		log "trusting X-Forwarded-For from $gateway, where a reverse proxy on this server connects from (OPENLOG_API_TRUSTED_PROXIES)"
		dc up -d --wait --wait-timeout 600 openlog || die "openlog did not restart with OPENLOG_API_TRUSTED_PROXIES=$gateway"
		;;
	esac
fi

readyz_url="http://$(local_host "$admin_host"):$admin_port/readyz"
ready=
i=0
while [ $i -lt 60 ]; do
	ready=$(http_get "$readyz_url" | tr -d ' \t\r\n') && [ -n "$ready" ] && break
	i=$((i + 1))
	sleep 2
done
[ -n "$ready" ] || die "$readyz_url does not answer"
log "ready: $ready"

# --- encryption of the backups ------------------------------------------------------------------
if [ "$encrypt_backups" = 1 ]; then
	if [ -z "$backup_key" ]; then
		backup_key_file=$(openlog_admin "$(env_get OPENLOG_IMAGE)" backup keygen </dev/null) || die "openlog $version cannot encrypt backups; update it first"
		backup_key=$(printf '%s\n' "$backup_key_file" | sed -n 's/^# public key: //p')
	fi
	dc exec -T openlog /usr/local/bin/openlog-admin backup encrypt-for "$backup_key" </dev/null >&2 || die "the backups are not encrypted; see the message above"
	[ "$updater" != off ] || warn "no backup is made while openlog-updater does not run (--updater off)"
fi

# --- summary ------------------------------------------------------------------------------------
ui_url=$(env_get OPENLOG_PUBLIC_URL)
dc_cmd="docker compose -p $project -f $dir/docker-compose.yml --env-file $env_file"
direct="http://$ip:$api_port"
if is_loopback "$api_host"; then direct="http://$(local_host "$api_host"):$api_port on this server only"; fi
cat <<EOF

================================================================================================
 openlog $(json_str "$ready" version) is running
================================================================================================
 UI:            $ui_url   (direct: $direct)
 Owner:         $(env_get OPENLOG_BOOTSTRAP_OWNER_EMAIL)
EOF
if [ "$password_generated" = 1 ]; then
	printf ' Password:      %s   (generated, shown once; change it under Settings -> Security)\n' "$password"
fi
# The key once, for the person who installs. Later runs are upgrades, and what they print ends up in tickets and chats.
if [ "$fresh" = 1 ]; then
	shown_key=$(env_get OPENLOG_BOOTSTRAP_LICENSE_KEY) key_line=$shown_key
else
	shown_key="'<license key>'" key_line="unchanged; the keys are in the UI under Settings -> License keys"
fi
cat <<EOF
 License key:   $key_line
 Configuration: $env_file (secrets; keep a copy with your backups)

 Install the infra agent on each host:
   curl -fsSL $GITHUB/releases/latest/download/install.sh |
     sudo sh -s -- --license-key $shown_key --endpoint http://$ip:$otlp_port

 Updates:       openlog-updater mode '$updater'.
EOF
case $updater in
auto) echo "                New releases are installed automatically (PostgreSQL backup, migrations, health check, rollback)." ;;
notify) echo "                New releases are only reported in the UI; re-run this installer to upgrade." ;;
*) echo "                Disabled; re-run this installer to upgrade." ;;
esac
if [ -n "$backup_key_file" ]; then
	cat <<EOF

 BACKUP KEY     Backups are encrypted from now on. This is the only key that opens them. It is shown once and stored nowhere: put these
                lines into a password manager now. Without them no backup can be restored.

$backup_key_file

EOF
elif [ -n "$backup_key" ]; then
	echo "                Backups are encrypted for $backup_key."
fi
if [ -n "$restore" ]; then
	cat <<EOF
 Restored:      ${restore##*/}. Users, passwords and keys are those of the backup; logs, metrics and traces are not in it.
                Delete the private key from this server now, and point the DNS name of openlog here.
EOF
fi
cat <<EOF
                Re-running the installer upgrades the compose files and keeps $env_file.
 Back up:       cp $env_file <safe place>   (only encrypted backups hold it: re-run with --encrypt-backups, or Settings -> Server;
                without it stored passwords cannot be read)
                $dc_cmd exec -T postgres pg_dump -U openlog -d openlog -Fc > openlog.dump
                openlog-updater writes one a day to $dir/backups; a copy outside this server: Settings -> Server
 Manage:        $dc_cmd ps | logs -f openlog | down (keeps data)
EOF
api_upstream="$(local_host "$api_host"):$api_port"
otlp_upstream="$(local_host "$otlp_host"):$otlp_port"
if [ -n "$domain" ] && [ "$public_scheme" = https ]; then
	cat <<EOF

 HTTPS: point a TLS reverse proxy for $domain at $api_upstream, and optionally an ingest host at
 $otlp_upstream for agents (then use --endpoint https://<ingest host>). Caddy example (/etc/caddy/Caddyfile):
   $domain {
     reverse_proxy $api_upstream
   }
   ingest.$domain {
     reverse_proxy $otlp_upstream
   }
 The session cookie is Secure: sign in through https://$domain, not the direct URL.
EOF
else
	cat <<EOF

 HTTPS: put a reverse proxy (Caddy, nginx) in front of $api_upstream and $otlp_upstream, then re-run with
 --domain <host> (sets OPENLOG_PUBLIC_URL and OPENLOG_COOKIE_SECURE=true).
EOF
fi
expose_users=$api_port
if is_loopback "$api_host"; then expose_users="nothing directly ($api_port is bound to $api_host: users reach the UI through the reverse proxy)"; fi
expose_hosts=
is_loopback "$grpc_host" || expose_hosts=$grpc_port
is_loopback "$otlp_host" || expose_hosts="$expose_hosts${expose_hosts:+/}$otlp_port"
[ -n "$expose_hosts" ] || expose_hosts="nothing directly (OTLP ports are bound to the loopback interface: use the reverse proxy)"
keep_internal="keep $admin_port internal"
if is_loopback "$admin_host"; then keep_internal="$admin_port (metrics, health) answers on this server only"; fi
echo " Firewall:      expose $expose_users to users and $expose_hosts to monitored hosts; $keep_internal."
