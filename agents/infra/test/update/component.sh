#!/bin/bash
# The security sensor is kept current by the infra agent, under a real systemd (docs/contracts/security-sensor.md §8): a sensor installed by its
# .deb is taken over, upgraded with the agent, and a version that does not stay up is taken back and not tried again.
#
#   WORK=/tmp/openlog-component-e2e ./test/update/component.sh
#
# The same file runs on the host (builds, starts the container) and, with the argument "inside", in the container.
set -euo pipefail

if [ "${1:-}" != inside ]; then
	HERE=$(cd "$(dirname "$0")" && pwd)
	AGENT=$(cd "$HERE/../.." && pwd)
	SENSOR=$AGENT/../security
	WORK=${WORK:-$(mktemp -d)}
	ARCH=${ARCH:-$(docker version -f '{{.Server.Arch}}')}
	CONTAINER=openlog-infra-component-e2e
	IMAGE=openlog-infra-component-e2e:local
	rm -rf "${WORK:?}/bin" "$WORK/releases" "$WORK/keys" "$WORK/deb"
	mkdir -p "$WORK/bin" "$WORK/releases"
	cd "$AGENT"
	go run ./test/update/e2e keygen -out "$WORK/keys"
	PUB=$(tr -d '\n' <"$WORK/keys/key.pub")
	MOD=github.com/onuragtas/openlog/agents
	agent() { CGO_ENABLED=0 GOOS=linux GOARCH=$ARCH go build -trimpath -ldflags "-s -w -X $MOD/infra/internal/version.Version=$1 -X $MOD/infra/internal/release.trustedKeys=$PUB" -o "$WORK/bin/$1/openlog-infra-agent" ./cmd/openlog-infra-agent; }
	sensor() { (cd "$SENSOR" && CGO_ENABLED=0 GOOS=linux GOARCH=$ARCH go build -trimpath -ldflags "-s -w -X $MOD/security/internal/version.Version=$1" -o "$WORK/bin/$1/openlog-security-agent" ./cmd/openlog-security-agent); }
	for v in 0.9.1 0.9.2 0.9.3; do agent $v; done
	for v in 0.9.0 0.9.1 0.9.2; do sensor $v; done
	# 0.9.3 starts, and is gone a moment later: only the check after the installation can see that.
	printf '#!/bin/sh\nsleep 4\nexit 1\n' >"$WORK/bin/0.9.3/openlog-security-agent"
	UNIT=$SENSOR/packaging/systemd/openlog-security-agent.service
	sed 's/^Description=.*/&, unit of 0.9.2/' "$UNIT" >"$WORK/unit-0.9.2"
	cp "$UNIT" "$WORK/unit-0.9.1"
	cp "$UNIT" "$WORK/unit-0.9.3"
	for v in 0.9.1 0.9.2 0.9.3; do
		go run ./test/update/e2e release -seed "$WORK/keys/key.seed" -arch "$ARCH" -out "$WORK/releases" -base-url http://127.0.0.1:8080/releases -version $v \
			-binary "$WORK/bin/$v/openlog-infra-agent" -sensor "$WORK/bin/$v/openlog-security-agent" -sensor-unit "$WORK/unit-$v"
	done
	# The package as packaging/nfpm/security-agent.yaml lays it out, with its real scripts.
	D=$WORK/deb
	mkdir -p "$D/DEBIAN" "$D/opt/openlog/security-agent" "$D/usr/lib/systemd/system" "$D/usr/bin" "$D/etc/openlog-security-agent"
	install -m 0755 "$WORK/bin/0.9.0/openlog-security-agent" "$D/opt/openlog/security-agent/"
	ln -s /opt/openlog/security-agent "$D/opt/openlog/security-agent/current"
	ln -s /opt/openlog/security-agent/current/openlog-security-agent "$D/usr/bin/openlog-security-agent"
	install -m 0644 "$UNIT" "$D/usr/lib/systemd/system/"
	printf 'Package: openlog-security-agent\nVersion: 0.9.0-1\nArchitecture: %s\nMaintainer: openlog\nDescription: security sensor\n' "$ARCH" >"$D/DEBIAN/control"
	for s in preinstall:preinst postinstall:postinst preremove:prerm postremove:postrm; do install -m 0755 "$SENSOR/packaging/scripts/${s%%:*}.sh" "$D/DEBIAN/${s##*:}"; done
	cp "$HERE/component.sh" "$WORK/"
	cp "$AGENT/packaging/systemd/openlog-infra-agent.service" "$WORK/agent.service"
	docker build -q -t "$IMAGE" - >/dev/null <<-'EOF'
		FROM debian:12
		RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends systemd systemd-sysv dbus procps ca-certificates busybox && apt-get clean && \
		    systemctl mask getty.target console-getty.service systemd-logind.service systemd-remount-fs.service systemd-udevd.service systemd-udev-trigger.service systemd-firstboot.service
		STOPSIGNAL SIGRTMIN+3
		CMD ["/lib/systemd/systemd"]
	EOF
	trap 'docker rm -f "$CONTAINER" >/dev/null 2>&1' EXIT
	docker rm -f "$CONTAINER" >/dev/null 2>&1 || true
	docker run -d --name "$CONTAINER" --privileged --cgroupns=host -v /sys/fs/cgroup:/sys/fs/cgroup:rw --tmpfs /run --tmpfs /run/lock -v "$WORK":/work "$IMAGE" >/dev/null
	docker exec "$CONTAINER" systemctl is-system-running --wait >/dev/null 2>&1 || true
	docker exec "$CONTAINER" bash /work/component.sh inside
	exit
fi

umask 022
ROOT=/opt/openlog/infra-agent
SEC=/opt/openlog/security-agent
CONFIG=/etc/openlog-infra-agent/config.yaml
STATE=/var/lib/openlog-infra-agent/security-agent/state.json
fail() {
	echo "FAILED: $*"
	ls -la "$SEC" "$SEC/versions" 2>/dev/null || true
	cat "$ROOT/security-agent-status.json" "$STATE" 2>/dev/null || true
	journalctl --no-pager -n 60 -u openlog-infra-agent -u openlog-security-agent || true
	exit 1
}
running() { # version of the program that runs, not of the one on the disk
	local pid
	pid=$(systemctl show -p MainPID --value openlog-security-agent)
	[ "$pid" != 0 ] && "/proc/$pid/exe" -version 2>/dev/null | head -1 || echo none
}
wait_running() { # version seconds
	local end=$(($(date +%s) + $2))
	until running | grep -qw "$1"; do
		[ "$(date +%s)" -lt $end ] || fail "sensor $1 does not run: $(running)"
		sleep 1
	done
	echo "ok   sensor $1 runs"
}
wait_phase() { # phase seconds
	local end=$(($(date +%s) + $2))
	until grep -q "\"phase\": \"$1\"" "$STATE" 2>/dev/null; do
		[ "$(date +%s)" -lt $end ] || fail "no phase $1"
		sleep 1
	done
	echo "ok   phase $1"
}
agent() { # version: what the agent's own update does, without waiting for it
	mkdir -p "$ROOT/versions/$1"
	install -m 0755 "/work/bin/$1/openlog-infra-agent" "$ROOT/versions/$1/"
	cp "/work/releases/$1/manifest.json" "/work/releases/$1/manifest.json.sig" "$ROOT/versions/$1/"
	ln -sfn "versions/$1" "$ROOT/current"
	systemctl restart openlog-infra-agent
	echo "== infra agent $1"
}

systemd-run --unit=openlog-e2e-releases busybox httpd -f -p 127.0.0.1:8080 -h /work 2>/dev/null
useradd --system --no-create-home --home-dir /var/lib/openlog-infra-agent --shell /usr/sbin/nologin openlog-agent
mkdir -p "$ROOT" /etc/openlog-infra-agent
cat >"$CONFIG" <<-'EOF'
	license_key: e2e-license
	endpoint: http://127.0.0.1:8080
	containers: {enabled: false}
	security_agent: {health_check_after: 15s}
EOF
chown root:openlog-agent "$CONFIG"
chmod 0640 "$CONFIG"
install -m 0644 /work/agent.service /etc/systemd/system/openlog-infra-agent.service
mkdir -p /etc/systemd/system/openlog-infra-agent.service.d
printf '[Service]\nEnvironment=OPENLOG_AGENT_CONTAINER=0\nRestartSec=1\n' >/etc/systemd/system/openlog-infra-agent.service.d/10-e2e.conf
systemctl daemon-reload

agent 0.9.1
sleep 45
[ ! -e "$SEC" ] || fail "the sensor was installed on a host that has none"
echo "ok   nothing is installed without being asked for"

dpkg-deb --root-owner-group -b /work/deb /tmp/sensor.deb >/dev/null
dpkg -i /tmp/sensor.deb >/dev/null
echo "== package 0.9.0 installed"
wait_running 0.9.1 90
wait_phase applied 90

agent 0.9.2
wait_running 0.9.2 90
wait_phase applied 90
systemctl cat openlog-security-agent | grep -q 'unit of 0.9.2' || fail "the unit of the new version is not used"
echo "ok   the unit came with the version"

agent 0.9.3
wait_phase rolled_back 120
wait_running 0.9.2 30
sleep 70
running | grep -qw 0.9.2 || fail "the version that failed was installed again"
echo "ok   0.9.3 is not tried again"

dpkg -r openlog-security-agent >/dev/null
systemctl daemon-reload
{ [ ! -e "$SEC" ] && [ ! -e /etc/systemd/system/openlog-security-agent.service ]; } || fail "the package left something behind"
systemctl is-active --quiet openlog-security-agent && fail "the sensor still runs after the package was removed"
echo "ok   removing the package removes everything"
echo "ALL PASSED"
