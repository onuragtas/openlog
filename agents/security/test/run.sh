#!/usr/bin/env bash
# The security sensor against a real backend, in throwaway containers (docs/contracts/security-sensor.md §9).
#
#   agents/security/test/run.sh kernel             load the eBPF programs in this Docker host's kernel and see their events;
#                                                  COST=1 also measures what a datagram of UDP costs more
#   agents/security/test/run.sh up                 start PostgreSQL, Kafka, ClickHouse and openlog-allinone
#   agents/security/test/run.sh scenarios IMAGE    harmless attacks in a container of IMAGE; prints how long each took to become a finding
#   agents/security/test/run.sh upgrade IMAGE      an ordinary package upgrade and installation; nothing may become a finding
#   agents/security/test/run.sh outage IMAGE       attacks while openlog cannot be reached, the sensor killed in between; every one must arrive afterwards
#   agents/security/test/run.sh load IMAGE [CPU]   200 programs a second for 8 minutes: what the sensor uses, and whether it says what it gave up
#   agents/security/test/run.sh unit IMAGE PACKAGE the packaged service under systemd with its sandbox, in a container that runs systemd
#   agents/security/test/run.sh posture IMAGE      a wrong setting and a decoy file that is opened become findings; put right, the setting's finding closes
#   agents/security/test/run.sh programs IMAGE     what the services of a host run, compared with what a CI said it built (docs/contracts/program-origin.md)
#   agents/security/test/run.sh udp IMAGE [CPU]    outgoing UDP: learned for itself, then a finding, no word about a mere connect(); then 5 minutes of load
#   agents/security/test/run.sh people IMAGE       attaching to another process, the account of a CI, and the first program of a person; and what of it is ordinary
#   agents/security/test/run.sh down               remove everything this script started
#
# Needs Docker and Go. The containers are --privileged, because the sensor loads eBPF programs, and have a PID namespace of their own: the sensor in them reports
# the processes of that container and of nothing else on the machine.
#
# What a container cannot show: a boot, a kernel older than this machine's, and how the sensor shares a kernel with an auditd that has rules loaded.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
name=${SENSORTEST_NAME:-openlog-sensortest}
work=${OPENLOG_SENSORTEST_DIR:-${TMPDIR:-/tmp}/$name}
pg_port=${PG_PORT:-27598} ch_port=${CH_PORT:-19198} kafka_port=${KAFKA_PORT:-19298} ingest_port=${INGEST_PORT:-14398} api_port=${API_PORT:-18398}
license=sensor-test-license
mkdir -p "$work"
arch=$(docker version --format '{{.Server.Arch}}')

die() { echo "error: $*" >&2; exit 1; }
ch() { docker exec "$name-ch" clickhouse-client --user openlog --password openlog -q "$1"; }
sql() { docker exec "$name-pg" psql -U openlog -d openlog -qAt -F ' | ' -c "$1"; }

build() { # NOBUILD=1: use what the last run built, so that several can run at once
	[ "${NOBUILD:-}" != 1 ] || return 0
	(cd "$root/agents/security" && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -o "$work/openlog-security-agent" ./cmd/openlog-security-agent)
	(cd "$root/agents/security" && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -o "$work/idle" ./test/idle)
	(cd "$root/agents/security" && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -o "$work/attach" ./test/attach)
	(cd "$root/agents/infra" && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -o "$work/openlog-infra-agent" ./cmd/openlog-infra-agent)
}

up() {
	docker run -d --name "$name-pg" -e POSTGRES_USER=openlog -e POSTGRES_PASSWORD=openlog -p "127.0.0.1:$pg_port:5432" -m 300m postgres:16-alpine >/dev/null
	docker run -d --name "$name-ch" --hostname clickhouse -e CLICKHOUSE_USER=openlog -e CLICKHOUSE_PASSWORD=openlog -m 2g --ulimit nofile=262144:262144 \
		-v "$root/deploy/compose/clickhouse/openlog-cluster.xml:/etc/clickhouse-server/config.d/openlog-cluster.xml:ro" \
		-p "127.0.0.1:$ch_port:9000" clickhouse/clickhouse-server:25.8 >/dev/null
	docker run -d --name "$name-kafka" --hostname kafka --add-host kafka:127.0.0.1 -m 900m -p "127.0.0.1:$kafka_port:9092" \
		-e CLUSTER_ID=MkU3OEVBNTcwNTJENDM2Qk -e KAFKA_NODE_ID=1 -e KAFKA_PROCESS_ROLES=broker,controller -e KAFKA_HEAP_OPTS="-Xmx400m -Xms200m" \
		-e KAFKA_LISTENERS=INTERNAL://:19092,EXTERNAL://:9092,CONTROLLER://:9093 \
		-e KAFKA_ADVERTISED_LISTENERS="INTERNAL://kafka:19092,EXTERNAL://127.0.0.1:$kafka_port" \
		-e KAFKA_LISTENER_SECURITY_PROTOCOL_MAP=INTERNAL:PLAINTEXT,EXTERNAL:PLAINTEXT,CONTROLLER:PLAINTEXT \
		-e KAFKA_INTER_BROKER_LISTENER_NAME=INTERNAL -e KAFKA_CONTROLLER_LISTENER_NAMES=CONTROLLER -e KAFKA_CONTROLLER_QUORUM_VOTERS=1@localhost:9093 \
		-e KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR=1 -e KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR=1 -e KAFKA_TRANSACTION_STATE_LOG_MIN_ISR=1 \
		-e KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS=0 -e KAFKA_MESSAGE_MAX_BYTES=12582912 "${KAFKA_IMAGE:-apache/kafka:4.1.0}" >/dev/null
	until docker exec "$name-pg" pg_isready -qU openlog && docker exec "$name-ch" wget -qO- http://127.0.0.1:8123/ping >/dev/null 2>&1 &&
		docker exec "$name-kafka" /opt/kafka/bin/kafka-broker-api-versions.sh --bootstrap-server localhost:19092 >/dev/null 2>&1; do sleep 2; done
	(cd "$root" && go build -o "$work/openlog-allinone" ./cmd/openlog-allinone && go build -o "$work/openlog-admin" ./cmd/openlog-admin)
	backend_env
	OPENLOG_BOOTSTRAP_TENANT_ID=default OPENLOG_BOOTSTRAP_ORG_NAME=Test OPENLOG_BOOTSTRAP_OWNER_EMAIL=owner@example.com \
		OPENLOG_BOOTSTRAP_OWNER_PASSWORD=throwaway-password-1 OPENLOG_BOOTSTRAP_LICENSE_KEY=$license "$work/openlog-admin" bootstrap
	nohup "$work/openlog-allinone" >"$work/backend.log" 2>&1 &
	echo $! >"$work/backend.pid"
	for _ in $(seq 90); do curl -fsS "http://127.0.0.1:$api_port/healthz" >/dev/null 2>&1 && break; sleep 1; done
	echo "backend up; log: $work/backend.log"
}

backend_env() {
	export OPENLOG_AUTH_MODE=postgres OPENLOG_POSTGRES_DSN="postgres://openlog@127.0.0.1:$pg_port/openlog?sslmode=disable" OPENLOG_POSTGRES_PASSWORD=openlog \
		OPENLOG_KAFKA_BROKERS=127.0.0.1:$kafka_port OPENLOG_KAFKA_PARTITIONS=1 OPENLOG_KAFKA_REPLICATION_FACTOR=1 OPENLOG_CLICKHOUSE_ADDR=127.0.0.1:$ch_port \
		OPENLOG_CLICKHOUSE_USER=openlog OPENLOG_CLICKHOUSE_PASSWORD=openlog OPENLOG_MIGRATE_ON_START=true OPENLOG_INGEST_HTTP_ADDR=0.0.0.0:$ingest_port \
		OPENLOG_INGEST_GRPC_ADDR=127.0.0.1:$((ingest_port + 1)) OPENLOG_API_HTTP_ADDR=127.0.0.1:$api_port OPENLOG_ADMIN_ADDR=127.0.0.1:$((api_port + 1)) \
		OPENLOG_VULN_FEED_URL=off OPENLOG_UPDATE_CHECK_ENABLED=false
}

down() {
	[ ! -f "$work/backend.pid" ] || kill "$(cat "$work/backend.pid")" 2>/dev/null || true
	rm -f "$work/backend.pid"
	for c in $(docker ps -aq --filter "name=^$name-"); do docker rm -fv "$c" >/dev/null; done
}

# host IMAGE: a container that looks like a host with both agents; its name is printed.
host() {
	local c
	c=$name-host-$(echo "$1" | tr ':/.' '---')
	docker rm -fv "$c" >/dev/null 2>&1 || true
	docker run -d --name "$c" --hostname "$c" --privileged --add-host host.docker.internal:host-gateway \
		-v "$work:/work:ro" -v "$here:/test:ro" "$1" sleep infinity >/dev/null
	docker exec "$c" sh /test/inside.sh setup "http://host.docker.internal:$ingest_port" "$license" >&2
	echo "$c"
}

start() {
	docker exec -d "$1" sh -c 'mkdir -p /run/openlog-infra-agent; exec /work/openlog-infra-agent -config /etc/openlog-infra-agent/config.yaml >/var/log/infra.log 2>&1'
	# The user and the capabilities of the systemd unit; without systemd the rest of its sandbox is not there.
	docker exec -d -e "OPENLOG_SECURITY_CPU_PERCENT=${CPU:-}" -e "OPENLOG_SECURITY_DECOYS=${DECOYS:-}" \
		-e "OPENLOG_SECURITY_CHECKS=${CHECKS:-}" -e "OPENLOG_SECURITY_WATCH=/etc/shop.conf" -e "OPENLOG_SECURITY_GUARD=/srv/app/key.pem=java" "$1" sh /test/inside.sh sensor
}

host_id() { docker exec "$1" cat /run/openlog-infra-agent/host-id; }

wait_sql() { # seconds, query that prints something when it is done
	local end=$((SECONDS + $1))
	while [ $SECONDS -lt $end ]; do [ -z "$(sql "$2")" ] || return 0; sleep 1; done
	return 1
}

baseline() {
	wait_sql 180 "SELECT 1 FROM security_file_heads WHERE host_id = '$1' HAVING count(*) = 12" || die "no baseline of $1"
	wait_sql 60 "SELECT 1 FROM security_sensors WHERE host_id = '$1' AND status->>'version' <> ''" || die "no status of $1"
}

findings() { sql "SELECT severity, rule_id, item, title FROM security_findings WHERE subject_id = '$1' AND rule_id NOT LIKE 'openlog.sensor-degraded' ORDER BY first_seen_at"; }

scenarios() {
	build
	local c id failed=0 rule what
	c=$(host "$1")
	start "$c"
	for _ in $(seq 60); do docker exec "$c" test -s /run/openlog-infra-agent/host-id && break; sleep 1; done
	id=$(host_id "$c")
	baseline "$id"
	echo "$1: host $id"
	sql "SELECT 'sensor: ' || status::text FROM security_sensors WHERE host_id = '$id'"
	[ -z "$(findings "$id")" ] || { echo "findings before anything happened:"; findings "$id"; failed=1; }
	while read -r what rule; do
		local from took=""
		from=$(date +%s)
		docker exec "$c" sh /test/inside.sh "$what" >/dev/null 2>&1 || true
		if wait_sql 60 "SELECT 1 FROM security_findings WHERE subject_id = '$id' AND rule_id = '$rule' AND last_seen_at >= to_timestamp($from - 1)"; then
			took=$(($(date +%s) - from))
			echo "ok    ${took}s  $what -> $rule"
		else
			echo "FAIL  60s+ $what -> $rule"
			failed=1
		fi
	done <<-LIST
		attack_key openlog.sensor-ssh-key
		attack_suid openlog.sensor-setuid-file
		attack_sudoers openlog.sensor-sudoers
		attack_unit openlog.sensor-systemd-unit
		attack_cron openlog.sensor-cron
		attack_sshd openlog.sensor-sshd-config
		attack_pam openlog.sensor-pam
		attack_preload openlog.sensor-preload
		attack_shell openlog.sensor-reverse-shell
		attack_temp openlog.sensor-temp-program
		attack_hidden_suid openlog.sensor-setuid-run
		attack_command openlog.sensor-suspicious-command
		attack_profile openlog.sensor-profile
		attack_watched openlog.sensor-watched-file
		attack_program openlog.sensor-program-system
		attack_tool openlog.sensor-program-local
		attack_guarded openlog.posture-guarded-read
		attack_account openlog.sensor-account-file
		attack_group openlog.sensor-account-group
		attack_trail openlog.sensor-log-shrunk
		attack_wipe openlog.sensor-cron
	LIST
	wait_sql 90 "SELECT 1 FROM security_findings WHERE subject_id = '$id' AND rule_id = 'openlog.posture-account-root' AND status = 'open'" || { echo "FAIL  the second root account is no finding"; failed=1; }
	# useradd does its work with the tools for accounts, and the log says what it did.
	docker exec "$c" sh -c 'useradd -m carol && gpasswd -a carol adm' >/dev/null
	sleep 15
	[ "$(sql "SELECT count(*) FROM security_findings WHERE subject_id = '$id' AND (item LIKE 'carol%' OR rule_id = 'openlog.sensor-account-file' AND occurrences > 1)")" = 0 ] ||
		{ echo "FAIL  useradd was taken for somebody's editor"; failed=1; }
	echo "--- evidence the sensor took"
	ch "SELECT JSONExtractString(detail, 'trigger'), JSONExtractString(detail, 'program'), length(detail), length(JSONExtractArrayRaw(detail, 'sections')) FROM openlog.security_events WHERE host_id = '$id' AND kind = 'evidence'"
	[ "$(ch "SELECT count() > 0 FROM openlog.security_events WHERE host_id = '$id' AND kind = 'evidence' AND JSONExtractString(detail, 'trigger') = 'socket'")" = 1 ] || { echo "FAIL  no evidence of the shell"; failed=1; }
	echo "--- all findings"
	findings "$id"
	docker exec "$c" sh /test/inside.sh usage || true
	echo "--- stopping the sensor"
	local from
	from=$(date +%s)
	docker exec "$c" sh /test/inside.sh stop_sensor
	if wait_sql 300 "SELECT 1 FROM security_findings WHERE subject_id = '$id' AND rule_id = 'openlog.sensor-silent' AND status = 'open'"; then
		echo "ok    $(($(date +%s) - from))s  sensor stopped -> openlog.sensor-silent"
	else
		echo "FAIL  300s+ sensor stopped"
		failed=1
	fi
	[ "${KEEP:-}" = 1 ] || docker rm -fv "$c" >/dev/null
	return $failed
}

upgrade() {
	build
	local c id
	c=$(host "$1")
	start "$c"
	for _ in $(seq 60); do docker exec "$c" test -s /run/openlog-infra-agent/host-id && break; sleep 1; done
	id=$(host_id "$c")
	baseline "$id"
	echo "$1: host $id; upgrading"
	docker exec "$c" sh /test/inside.sh upgrade
	sleep "${SETTLE:-240}" # longer than a change can be held back
	echo "--- files reported as changed by now"
	sql "SELECT category, count(*), count(*) FILTER (WHERE data->>'pristine' = 'true') FROM security_files f WHERE host_id = '$id' AND changed_at >
		(SELECT max(baseline_at) + interval '5 seconds' FROM security_file_heads h WHERE h.host_id = f.host_id) GROUP BY 1 ORDER BY 1"
	local found
	found=$(findings "$id" | grep -E 'sensor-(ssh|sudoers|sshd|pam|cron|systemd|preload|setuid|temp|priv|fileless|susp|reverse|account|profile|watched|program|log|module)|posture-(account|preload|pam|hardening)' || true)
	[ "${KEEP:-}" = 1 ] || docker rm -fv "$c" >/dev/null
	if [ -n "$found" ]; then
		echo "FAIL  an ordinary upgrade became findings:"
		echo "$found"
		return 1
	fi
	echo "ok    no findings"
}

ready() { # IMAGE: a host with a baseline; sets c and id
	build
	c=$(host "$1")
	start "$c"
	for _ in $(seq 60); do docker exec "$c" test -s /run/openlog-infra-agent/host-id && break; sleep 1; done
	id=$(host_id "$c")
	baseline "$id"
}

outage() {
	local c id
	ready "$1"
	kill -STOP "$(cat "$work/backend.pid")"
	echo "$1: openlog does not answer"
	docker exec "$c" sh /test/inside.sh attack_key
	sleep 8
	# Added and removed again before anybody could be told.
	docker exec "$c" sh /test/inside.sh attack_sudoers
	sleep 8
	docker exec "$c" rm /etc/sudoers.d/90-alice
	docker exec "$c" sh /test/inside.sh attack_shell
	sleep 5
	docker exec "$c" pkill -9 -x openlog-securit
	docker exec "$c" sh -c 'echo "waiting in the queue: $(ls /var/lib/openlog-security-agent/queue | grep -c pb$) files"'
	docker exec -d "$c" sh /test/inside.sh sensor
	sleep 60
	kill -CONT "$(cat "$work/backend.pid")"
	if wait_sql 150 "SELECT 1 FROM security_findings WHERE subject_id = '$id' AND rule_id IN ('openlog.sensor-ssh-key', 'openlog.sensor-sudoers', 'openlog.sensor-reverse-shell') HAVING count(DISTINCT rule_id) = 3"; then
		echo "ok    all three arrived"
	else
		echo "FAIL  after the outage:"
		findings "$id"
		return 1
	fi
	findings "$id"
	sql "SELECT 'lost: ' || (status->>'lost') FROM security_sensors WHERE host_id = '$id'"
	[ "${KEEP:-}" = 1 ] || docker rm -fv "$c" >/dev/null
}

posture() {
	build
	local c id from
	c=$(host "$1")
	docker exec "$c" sh /test/inside.sh wrong_setup
	DECOYS=/root/old-passwords.txt start "$c"
	for _ in $(seq 60); do docker exec "$c" test -s /run/openlog-infra-agent/host-id && break; sleep 1; done
	id=$(host_id "$c")
	baseline "$id"
	wait_sql 240 "SELECT 1 FROM security_findings WHERE subject_id = '$id' AND rule_id = 'openlog.posture-sudo-nopasswd' AND status = 'open'" || die "the setting is no finding"
	# Comparing the system's programs with their packages is the last one and takes minutes, because the checks get 0.3% of a CPU.
	wait_sql 1500 "SELECT 1 FROM security_posture WHERE host_id = '$id' HAVING count(*) = 18" || die "not every check reported"
	docker exec "$c" sh /test/inside.sh usage | sed -n 1p
	sql "SELECT check_name, complete_at IS NOT NULL, error FROM security_posture WHERE host_id = '$id' ORDER BY 1"
	from=$(date +%s)
	docker exec "$c" cat /root/old-passwords.txt >/dev/null
	wait_sql 60 "SELECT 1 FROM security_findings WHERE subject_id = '$id' AND rule_id = 'openlog.posture-decoy-read' AND kind = 'event'" || die "the decoy was opened and nobody said so"
	echo "ok    $(($(date +%s) - from))s  decoy opened -> openlog.posture-decoy-read"
	sql "SELECT 'evidence: ' || (evidence->0->>'text') FROM security_findings WHERE subject_id = '$id' AND rule_id = 'openlog.posture-decoy-read'"
	docker exec "$c" sh /test/inside.sh right_setup # the checks run again when the sensor starts
	DECOYS=/root/old-passwords.txt start "$c"
	wait_sql 240 "SELECT 1 FROM security_findings WHERE subject_id = '$id' AND rule_id = 'openlog.posture-sudo-nopasswd' AND status = 'resolved' AND resolve_reason = 'fixed'" || die "the setting was put right and the finding is open"
	echo "ok    the finding closed by itself"
	findings "$id"
	[ "${KEEP:-}" = 1 ] || docker rm -fv "$c" >/dev/null
}

load() {
	local c id
	ready "$1"
	docker exec "$c" sh /test/inside.sh usage | sed -n 1p
	docker exec -d "$c" sh /test/inside.sh load 480
	for _ in $(seq 9); do
		sleep 60
		docker exec "$c" sh /test/inside.sh usage | sed -n 1p
		sql "SELECT 'status: shedding ' || (status->>'shedding') || ', cpu ' || round((status->>'cpu_percent')::numeric, 1) || '%, memory ' || ((status->>'memory_bytes')::bigint >> 20) ||
			' MB, lost ' || (status->>'lost') || ', shed ' || (status->>'shed') || ' ' || coalesce(status->>'shedding_reason', '') FROM security_sensors WHERE host_id = '$id'"
	done
	sql "SELECT severity, rule_id, item, status, title FROM security_findings WHERE subject_id = '$id'"
	[ "${KEEP:-}" = 1 ] || docker rm -fv "$c" >/dev/null
}

udp() {
	local c id from
	ready "$1"
	wait_sql 60 "SELECT 1 FROM security_sensors WHERE host_id = '$id' AND (status->>'udp')::bool AND udp_learning_since IS NOT NULL" || die "the sensor does not say that it sees UDP"
	docker exec "$c" sh /test/inside.sh udp_setup
	docker exec "$c" sh /test/inside.sh udp_send 203.0.113.7 443
	wait_sql 60 "SELECT 1 FROM security_outbound_seen WHERE host_id = '$id' AND program = '/usr/local/bin/app' AND destination = 'udp:203.0.113.7'" || die "a datagram was not seen"
	sql "UPDATE security_settings SET outbound_started_at = now() - interval '9 days'; UPDATE security_sensors SET learning_since = now() - interval '9 days' WHERE host_id = '$id'"
	docker exec "$c" sh /test/inside.sh udp_send 198.18.0.9 4444
	sleep 25
	[ "$(sql "SELECT count(*) FROM security_findings WHERE subject_id = '$id' AND rule_id = 'openlog.sensor-outbound'")" = 0 ] || die "UDP was judged by the learning of TCP"
	echo "ok    a host that has learned TCP learns UDP for itself"
	sql "UPDATE security_outbound_seen SET first_seen = now() - interval '8 days' WHERE host_id = '$id'; UPDATE security_sensors SET udp_learning_since = now() - interval '8 days' WHERE host_id = '$id'"
	sleep 310 # learned connections are kept in memory for 5 minutes, and the sensor counts equal events for as long
	from=$(date +%s)
	docker exec "$c" sh /test/inside.sh udp_connect 192.0.2.1 53
	docker exec "$c" sh /test/inside.sh udp_send 203.0.113.7 443
	docker exec "$c" sh /test/inside.sh udp_send 198.19.0.9 4444
	wait_sql 60 "SELECT 1 FROM security_findings WHERE subject_id = '$id' AND item = '/usr/local/bin/app to 198.19.0.9:4444/udp'" || die "new, and no finding"
	echo "ok    $(($(date +%s) - from))s  new destination over UDP -> openlog.sensor-outbound"
	[ "$(sql "SELECT count(*) FROM security_findings WHERE subject_id = '$id' AND rule_id = 'openlog.sensor-outbound'")" = 1 ] || { findings "$id"; die "more findings than the one"; }
	[ "$(ch "SELECT count() FROM openlog.security_events WHERE host_id = '$id' AND peer_ip = '192.0.2.1'")" = 0 ] || die "connect() alone was reported"
	echo "ok    connect() without a datagram is not reported"
	echo "--- load"
	docker exec "$c" sh /test/inside.sh usage | sed -n 1p
	docker exec -d "$c" sh /test/inside.sh udp_load 300
	for _ in $(seq 5); do
		sleep 62
		docker exec "$c" sh /test/inside.sh usage | sed -n 1p
		sql "SELECT 'status: shedding ' || (status->>'shedding') || ', cpu ' || round((status->>'cpu_percent')::numeric, 2) || '%, memory ' || ((status->>'memory_bytes')::bigint >> 20) ||
			' MB, lost ' || (status->>'lost') || ', shed ' || (status->>'shed') FROM security_sensors WHERE host_id = '$id'"
	done
	docker exec "$c" cat /tmp/udp_load.log
	ch "SELECT 'events: ' || toString(count()) FROM openlog.security_events WHERE host_id = '$id' AND kind = 'datagram'"
	findings "$id" | grep sensor-outbound
	[ "${KEEP:-}" = 1 ] || docker rm -fv "$c" >/dev/null
}

people() {
	local c id from
	ready "$1"
	wait_sql 60 "SELECT 1 FROM security_sensors WHERE host_id = '$id' AND (status->>'attach')::bool AND (status->>'sessions')::bool" || die "the sensor does not say that it sees this"
	docker exec "$c" sh /test/inside.sh person_setup
	docker exec "$c" sh /test/inside.sh ordinary
	docker exec "$c" sh /test/inside.sh session sshd /usr/local/lib/one
	wait_sql 60 "SELECT 1 FROM security_baselines WHERE host_id = '$id' AND value = 'alice: /usr/local/lib/one'" || die "what a person runs was not learned"
	sleep 15
	[ "$(sql "SELECT count(*) FROM security_findings WHERE subject_id = '$id' AND rule_id ~ 'ptrace|ci-account|new-program'")" = 0 ] || { findings "$id"; die "something ordinary is a finding"; }
	echo "ok    strace of an own program, ps, a build and a person who is learned: no finding"
	sql "UPDATE security_learning SET since = now() - interval '15 days' WHERE host_id = '$id' AND rule_id = 'openlog.sensor-new-program'"
	docker exec "$c" sh /test/inside.sh session cron /usr/local/lib/cronjob
	for what in attack_ptrace:openlog.sensor-ptrace attack_ci:openlog.sensor-ci-account-command 'session sshd /usr/local/lib/one /usr/local/lib/two /usr/local/lib/three:openlog.sensor-new-program'; do
		from=$(date +%s)
		# shellcheck disable=SC2086 # words on purpose
		docker exec "$c" sh /test/inside.sh ${what%:*}
		wait_sql 60 "SELECT 1 FROM security_findings WHERE subject_id = '$id' AND rule_id = '${what##*:}'" || die "${what%:*} is no finding"
		echo "ok    $(($(date +%s) - from))s  ${what%:*} -> ${what##*:}"
	done
	sleep 15
	findings "$id" | grep -E 'ptrace|ci-account|new-program'
	[ "$(sql "SELECT count(*) FROM security_findings WHERE subject_id = '$id' AND rule_id ~ 'ptrace|ci-account|new-program'")" = 3 ] || die "not one finding each"
	[ "$(sql "SELECT count(*) FROM security_baselines WHERE host_id = '$id' AND value LIKE '%cronjob' OR host_id = '$id' AND reported AND value LIKE '%/one'")" = 0 ] || die "a job of cron, or a known program, was taken for something new of a person"
	[ "${KEEP:-}" = 1 ] || docker rm -fv "$c" >/dev/null
}

unit() {
	build
	local c id from pkg
	c=$name-host-unit
	pkg=$(basename "$2")
	cp "$2" "$work/$pkg"
	docker rm -fv "$c" >/dev/null 2>&1 || true
	docker run -d --name "$c" --hostname "$c" --privileged --add-host host.docker.internal:host-gateway --tmpfs /run -v "$work:/work:ro" -v "$here:/test:ro" "$1" \
		sh /test/inside.sh boot "http://host.docker.internal:$ingest_port" "$license" >/dev/null
	for _ in $(seq 180); do docker exec "$c" systemctl is-active -q multi-user.target 2>/dev/null && break; sleep 1; done
	docker exec "$c" systemd-run -q --unit infra --property=RuntimeDirectory=openlog-infra-agent /work/openlog-infra-agent -config /etc/openlog-infra-agent/config.yaml
	for _ in $(seq 60); do docker exec "$c" test -s /run/openlog-infra-agent/host-id && break; sleep 1; done
	docker exec "$c" sh /test/inside.sh install "/work/$pkg"
	id=$(host_id "$c")
	baseline "$id"
	sql "SELECT 'sensor: ' || status::text FROM security_sensors WHERE host_id = '$id'"
	docker exec "$c" sh /test/inside.sh inspect
	from=$(date +%s)
	docker exec "$c" sh /test/inside.sh attack_suid
	docker exec "$c" sh /test/inside.sh attack_shell
	wait_sql 60 "SELECT 1 FROM security_findings WHERE subject_id = '$id' AND rule_id IN ('openlog.sensor-setuid-file', 'openlog.sensor-reverse-shell') HAVING count(*) >= 2" ||
		die "the sandboxed service did not report both"
	echo "ok    $(($(date +%s) - from))s  setuid copy in /var/tmp and a shell on a connection, seen from inside the sandbox"
	docker exec "$c" journalctl -u openlog-security-agent --no-pager -n 15 -o cat
	[ "${KEEP:-}" = 1 ] || docker rm -fv "$c" >/dev/null
}

sign_in() { # the cookie is marked Secure, so it is carried by hand
	local answer
	answer=$(curl -fsS -D "$work/headers" "http://127.0.0.1:$api_port/api/v1/auth/login" -H 'Content-Type: application/json' -d '{"email":"owner@example.com","password":"throwaway-password-1"}')
	cookie=$(sed -n 's/^[Ss]et-[Cc]ookie: \(openlog_session=[^;]*\).*/\1/p' "$work/headers")
	csrf=$(echo "$answer" | sed -n 's/.*"csrf_token":"\([^"]*\)".*/\1/p')
}
api() { # method, path, body
	curl -fsS -X "$1" "http://127.0.0.1:$api_port/api/v1$2" -H "Cookie: $cookie" -H "X-CSRF-Token: $csrf" -H 'Content-Type: application/json' -d "$3"
}

origin() { sql "SELECT name, array_to_string(used_by, ','), skipped, verdict FROM security_origin_items WHERE host_id = '$1' AND gone_at IS NULL ORDER BY name"; }

programs() { # the sensor runs under its own systemd unit, with the sandbox of the package
	build
	local c id key
	c=$name-host-programs
	docker rm -fv "$c" >/dev/null 2>&1 || true
	docker run -d --name "$c" --hostname "$c" --privileged --add-host host.docker.internal:host-gateway --tmpfs /run -v "$work:/work:ro" -v "$here:/test:ro" \
		-v "$root/agents/security/packaging/systemd:/units:ro" "$1" sh /test/inside.sh boot "http://host.docker.internal:$ingest_port" "$license" >/dev/null
	for _ in $(seq 180); do docker exec "$c" systemctl is-active -q multi-user.target 2>/dev/null && break; sleep 1; done
	docker exec "$c" systemd-run -q --unit infra --property=RuntimeDirectory=openlog-infra-agent /work/openlog-infra-agent -config /etc/openlog-infra-agent/config.yaml
	for _ in $(seq 60); do docker exec "$c" test -s /run/openlog-infra-agent/host-id && break; sleep 1; done
	id=$(host_id "$c")
	docker exec "$c" sh /test/inside.sh services
	docker exec "$c" sh /test/inside.sh install_unit
	wait_sql 600 "SELECT 1 FROM security_origin_hosts WHERE host_id = '$id'" || die "the sensor reported no programs"
	echo "--- what runs"
	origin "$id"
	[ "$(sql "SELECT count(*) FROM security_origin_items WHERE host_id = '$id' AND name LIKE '/opt/vendor/%'")" = 0 ] || die "a program of a package was reported"

	sign_in
	api PUT /security/origin/settings '{"state":"preview","paths":["/opt/*/*"],"image_prefixes":[]}' >/dev/null
	key=$(api POST /api-keys '{"name":"ci-'"$RANDOM"'","role":"build_writer"}' | sed -n 's/.*"key":"\([^"]*\)".*/\1/p')
	curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $key" "http://127.0.0.1:$api_port/api/v1/security/findings" | grep -q 403 || die "the CI's key can read"
	# The step of the guide, as a pipeline runs it.
	docker exec "$c" cat /opt/shop/api >"$work/api"
	(cd "$work" && OPENLOG_URL=http://127.0.0.1:$api_port OPENLOG_BUILD_KEY=$key JOB=shop BUILD=41 COMMIT=abcdef1234 FILES=api sh "$here/report-build.sh")
	echo
	sql "UPDATE security_origin_items SET since = since - interval '20 minutes' WHERE host_id = '$id'"
	api PUT /security/origin/settings '{"state":"on","paths":["/opt/*/*"],"image_prefixes":[]}' >/dev/null
	wait_sql 150 "SELECT 1 FROM security_findings WHERE subject_id = '$id' AND rule_id = 'openlog.program-unknown-origin' AND item = '/opt/tool/run'" || die "the program that was copied by hand is no finding"
	echo "--- compared"
	origin "$id"
	[ "$(sql "SELECT count(*) FROM security_findings WHERE subject_id = '$id' AND rule_id LIKE 'openlog.program-%'")" = 1 ] || { findings "$id"; die "more findings than the one"; }

	echo "--- somebody replaces the program of the CI"
	docker exec "$c" sh /test/inside.sh replace
	docker exec "$c" systemctl restart openlog-security-agent # looks again
	wait_sql 600 "SELECT 1 FROM security_origin_items WHERE host_id = '$id' AND name = '/opt/shop/api' AND verdict = 'waiting'" || die "the other program was not seen"
	sql "UPDATE security_origin_items SET since = since - interval '20 minutes' WHERE host_id = '$id'"
	wait_sql 150 "SELECT 1 FROM security_findings WHERE subject_id = '$id' AND rule_id = 'openlog.program-changed' AND severity = 'critical'" || die "the replaced program is no finding"
	findings "$id" | grep program-
	sql "SELECT 'sensor: ' || round((status->>'cpu_percent')::numeric, 2) || '% CPU, ' || ((status->>'memory_bytes')::bigint >> 20) || ' MB' FROM security_sensors WHERE host_id = '$id'"
	echo "ok    programs"
	[ "${KEEP:-}" = 1 ] || docker rm -fv "$c" >/dev/null
}

case "${1:-}" in
kernel)
	(cd "$root/agents/security" && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go test -c -o "$work/kernel.test" ./internal/kernel)
	docker network create --ipv6 "$name-six" >/dev/null # UDP is tested over IPv6 too, and a container has no such address otherwise
	trap 'docker network rm "$name-six" >/dev/null' EXIT
	docker run --rm --privileged --pid=host --network "$name-six" -e OPENLOG_TEST_KERNEL=1 -e "OPENLOG_TEST_KERNEL_COST=${COST:-}" -v "$work:/t:ro" \
		"${2:-debian:bookworm-slim}" /t/kernel.test -test.run 'InTheKernel|DatagramCost' -test.v
	;;
up) up ;;
scenarios) scenarios "${2:?image}" ;;
upgrade) upgrade "${2:?image}" ;;
outage) outage "${2:?image}" ;;
posture) posture "${2:?image}" ;;
load) CPU=${3:-} load "${2:?image}" ;;
udp) CPU=${3:-} udp "${2:?image}" ;;
people) people "${2:?image}" ;;
unit) unit "${2:?image}" "${3:?package}" ;;
programs) programs "${2:?image}" ;;
findings) sql "SELECT subject_name, severity, rule_id, item, title, status FROM security_findings ORDER BY first_seen_at" ;;
sql) sql "$2" ;;
down) down ;;
*) sed -n '2,21p' "$0"; exit 2 ;;
esac
