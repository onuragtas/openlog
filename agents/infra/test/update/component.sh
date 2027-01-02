#!/bin/bash
# The security sensor and the eBPF profiler are kept current by the infra agent, under a real systemd (docs/contracts/security-sensor.md §8,
# ebpf-profiler.md §8): what its .deb installed is taken over, upgraded with the agent, and a version that does not stay up is taken back and not
# tried again. For the profiler also: a package of the time before this, a service its owner switched off, and removing either package.
#
#   WORK=/tmp/openlog-component-e2e ./test/update/component.sh [security-agent|ebpf-profiler]
#
# The same file runs on the host (builds, starts the container) and, with "inside" as the second argument, in the container. The profiler needs a kernel
# that lets a privileged container sample it.
set -euo pipefail

C=${1:-security-agent}
NAME=openlog-$C
case $C in
security-agent) SRC=security ;;
ebpf-profiler) SRC=ebpf ;;
*) echo "usage: $0 [security-agent|ebpf-profiler]" >&2; exit 2 ;;
esac

if [ "${2:-}" != inside ]; then
	HERE=$(cd "$(dirname "$0")" && pwd)
	AGENT=$(cd "$HERE/../.." && pwd)
	COMPONENT=$AGENT/../$SRC
	WORK=${WORK:-$(mktemp -d)}
	ARCH=${ARCH:-$(docker version -f '{{.Server.Arch}}')}
	CONTAINER=openlog-infra-component-e2e-$C
	IMAGE=openlog-infra-component-e2e:local
	rm -rf "${WORK:?}/bin" "$WORK/releases" "$WORK/keys" "$WORK/deb" "$WORK/deb-new" "$WORK/deb-same"
	mkdir -p "$WORK/bin" "$WORK/releases"
	cd "$AGENT"
	go run ./test/update/e2e keygen -out "$WORK/keys"
	PUB=$(tr -d '\n' <"$WORK/keys/key.pub")
	MOD=github.com/onuragtas/openlog/agents
	agent() { CGO_ENABLED=0 GOOS=linux GOARCH=$ARCH go build -trimpath -ldflags "-s -w -X $MOD/infra/internal/version.Version=$1 -X $MOD/infra/internal/release.trustedKeys=$PUB" -o "$WORK/bin/$1/openlog-infra-agent" ./cmd/openlog-infra-agent; }
	component() { (cd "$COMPONENT" && CGO_ENABLED=0 GOOS=linux GOARCH=$ARCH go build -trimpath -ldflags "-s -w -X $MOD/$SRC/internal/version.Version=$1" -o "$WORK/bin/$1/$NAME" "./cmd/$NAME"); }
	for v in 0.9.1 0.9.2 0.9.3 0.9.4; do agent $v; done
	for v in 0.9.0 0.9.1 0.9.2 0.9.4; do component $v; done
	# 0.9.3 starts, and is gone a moment later: only the check after the installation can see that.
	printf '#!/bin/sh\nsleep 4\nexit 1\n' >"$WORK/bin/0.9.3/$NAME"
	UNIT=$COMPONENT/packaging/systemd/$NAME.service
	sed 's/^Description=.*/&, unit of 0.9.2/' "$UNIT" >"$WORK/unit-0.9.2"
	cp "$UNIT" "$WORK/unit-0.9.1"
	cp "$UNIT" "$WORK/unit-0.9.3"
	cp "$UNIT" "$WORK/unit-0.9.4"
	for v in 0.9.1 0.9.2 0.9.3 0.9.4; do
		go run ./test/update/e2e release -seed "$WORK/keys/key.seed" -arch "$ARCH" -out "$WORK/releases" -base-url http://127.0.0.1:8080/releases -version $v \
			-binary "$WORK/bin/$v/openlog-infra-agent" -component "$C" -component-binary "$WORK/bin/$v/$NAME" -component-unit "$WORK/unit-$v"
	done
	# The package as packaging/nfpm lays it out, with its real scripts.
	package() { # directory version
		local D=$1 v=$2
		mkdir -p "$D/DEBIAN" "$D/opt/openlog/$C" "$D/usr/lib/systemd/system" "$D/usr/bin" "$D/etc/$NAME"
		install -m 0755 "$WORK/bin/$v/$NAME" "$D/opt/openlog/$C/"
		ln -s "/opt/openlog/$C/current/$NAME" "$D/usr/bin/$NAME"
		install -m 0644 "$UNIT" "$D/usr/lib/systemd/system/"
		printf 'Package: %s\nVersion: %s-1\nArchitecture: %s\nMaintainer: openlog\nDescription: %s\n' "$NAME" "$v" "$ARCH" "$C" >"$D/DEBIAN/control"
		for s in preinstall:preinst postinstall:postinst preremove:prerm postremove:postrm; do install -m 0755 "$COMPONENT/packaging/scripts/${s%%:*}.sh" "$D/DEBIAN/${s##*:}"; done
		(cd "$D" && find opt usr -type f -exec openssl md5 -r {} + | sed 's/ \*/  /' >DEBIAN/md5sums)
	}
	package "$WORK/deb" 0.9.0
	if [ "$C" = security-agent ]; then
		ln -s "/opt/openlog/$C" "$WORK/deb/opt/openlog/$C/current"
	else
		package "$WORK/deb-new" 0.9.0
		package "$WORK/deb-same" 0.9.4
		# "deb" is a package up to 0.1.177: no `current`, a unit that starts the packaged program, and scripts that know of neither.
		ln -sfn "/opt/openlog/$C/$NAME" "$WORK/deb/usr/bin/$NAME"
		sed -i.bak "s|^ExecStart=.*|ExecStart=/opt/openlog/$C/$NAME|" "$WORK/deb/usr/lib/systemd/system/$NAME.service"
		rm "$WORK/deb/usr/lib/systemd/system/$NAME.service.bak"
		# shellcheck disable=SC2016
		printf '#!/bin/sh\nset -e\n[ "$1" = configure ] || exit 0\nsystemctl daemon-reload\n[ -n "$2" ] || systemctl enable --now %s\n' "$NAME" >"$WORK/deb/DEBIAN/postinst"
		# shellcheck disable=SC2016
		printf '#!/bin/sh\nset -e\n[ "$1" = upgrade ] || rm -rf /opt/openlog/%s\n' "$C" >"$WORK/deb/DEBIAN/postrm"
		(cd "$WORK/deb" && find opt usr -type f -exec openssl md5 -r {} + | sed 's/ \*/  /' >DEBIAN/md5sums)
		for d in "$WORK/deb" "$WORK/deb-new" "$WORK/deb-same"; do printf 'OPENLOG_LICENSE_KEY=e2e\nOPENLOG_ENDPOINT=http://127.0.0.1:8080\n' >"$d/etc/$NAME/$NAME.env"; done
	fi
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
	docker exec "$CONTAINER" bash /work/component.sh "$C" inside
	exit
fi

umask 022
ROOT=/opt/openlog/infra-agent
DIR=/opt/openlog/$C
CONFIG=/etc/openlog-infra-agent/config.yaml
STATE=/var/lib/openlog-infra-agent/$C/state.json
fail() {
	echo "FAILED: $*"
	ls -la "$DIR" "$DIR/versions" 2>/dev/null || true
	cat "$ROOT/$C-status.json" "$STATE" 2>/dev/null || true
	journalctl --no-pager -n 60 -u openlog-infra-agent -u "$NAME" || true
	exit 1
}
running() { # version of the program that runs, not of the one on the disk
	local pid
	pid=$(systemctl show -p MainPID --value "$NAME")
	[ "$pid" != 0 ] && "/proc/$pid/exe" -version 2>/dev/null | head -1 || echo none
}
wait_running() { # version seconds
	local end=$(($(date +%s) + $2))
	until running | grep -qw "$1"; do
		[ "$(date +%s)" -lt $end ] || fail "$C $1 does not run: $(running)"
		sleep 1
	done
	echo "ok   $C $1 runs"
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
EOF
if [ "$C" = security-agent ]; then
	echo 'security_agent: {health_check_after: 15s}' >>"$CONFIG"
else
	# The section as packages up to 0.1.177 wrote it: nobody chose this "auto", so it installs nothing.
	cat >>"$CONFIG" <<-'EOF'
		ebpf_profiler:                   # keeps the whole-host CPU profiler current (docs/contracts/ebpf-profiler.md, D-149)
		  mode: auto                     # auto = install/upgrade where no package owns it; manual = report only; off = remove the managed install
		  health_check_after: 15s
	EOF
fi
chown root:openlog-agent "$CONFIG"
chmod 0640 "$CONFIG"
install -m 0644 /work/agent.service /etc/systemd/system/openlog-infra-agent.service
mkdir -p /etc/systemd/system/openlog-infra-agent.service.d
printf '[Service]\nEnvironment=OPENLOG_AGENT_CONTAINER=0\nRestartSec=1\n' >/etc/systemd/system/openlog-infra-agent.service.d/10-e2e.conf
systemctl daemon-reload

agent 0.9.1
sleep 45
[ ! -e "$DIR" ] || fail "$C was installed on a host that has none"
echo "ok   nothing is installed without being asked for"

dpkg-deb --root-owner-group -b /work/deb /tmp/component.deb >/dev/null
dpkg -i /tmp/component.deb >/dev/null
echo "== package 0.9.0 installed"
wait_running 0.9.1 90
wait_phase applied 90

agent 0.9.2
wait_running 0.9.2 90
wait_phase applied 90
systemctl cat "$NAME" | grep -q 'unit of 0.9.2' || fail "the unit of the new version is not used"
echo "ok   the unit came with the version"

verify() {
	dpkg --verify "$NAME" >/tmp/verify || true
	[ ! -s /tmp/verify ] || fail "dpkg --verify: $(cat /tmp/verify)"
	echo "ok   the files of the package are unchanged"
}
verify

if [ "$C" = ebpf-profiler ]; then
	systemctl disable --now "$NAME" 2>/dev/null
	agent 0.9.3
	sleep 60
	[ "$(running)" = none ] || fail "a service that its owner switched off was started"
	grep -q '"version": "0.9.2"' "$STATE" || fail "a service that its owner switched off was updated"
	echo "ok   what was switched off stays off"
	systemctl enable --now "$NAME" 2>/dev/null
else
	agent 0.9.3
fi
wait_phase rolled_back 150
wait_running 0.9.2 30
sleep 70
running | grep -qw 0.9.2 || fail "the version that failed was installed again"
echo "ok   0.9.3 is not tried again"

gone() {
	{ [ ! -e "$DIR" ] && [ ! -e "/etc/systemd/system/$NAME.service" ]; } || fail "the package left something behind"
	systemctl is-active --quiet "$NAME" && fail "$C still runs after the package was removed"
	echo "ok   removing the package removes everything"
}
dpkg -r "$NAME" >/dev/null
systemctl daemon-reload
if [ "$C" = ebpf-profiler ]; then
	# That package knows nothing about the unit in /etc; the next start of the infra agent removes it.
	systemctl restart openlog-infra-agent
	gone
	dpkg-deb --root-owner-group -b /work/deb-new /tmp/new.deb >/dev/null
	dpkg -i /tmp/new.deb >/dev/null
	echo "== package 0.9.0 of today installed"
	wait_running 0.9.0 30
	agent 0.9.4
	wait_running 0.9.4 120
	wait_phase applied 90
	verify
	openlog-ebpf-profiler -version | grep -qw 0.9.4 || fail "the command in the PATH is another version"
	dpkg -i /tmp/new.deb >/dev/null
	wait_running 0.9.0 10
	echo "ok   installing the package again runs the package"
	wait_running 0.9.4 120
	wait_phase applied 90
	dpkg -r "$NAME" >/dev/null
	gone
	dpkg-deb --root-owner-group -b /work/deb-same /tmp/same.deb >/dev/null
	dpkg -i /tmp/same.deb >/dev/null
	wait_running 0.9.4 30
	sleep 75
	[ ! -e "$DIR/versions" ] || fail "a package as new as the agent was taken over"
	running | grep -qw 0.9.4 || fail "the package does not run"
	echo "ok   a package as new as the agent is left alone"
	dpkg -r "$NAME" >/dev/null
fi
systemctl daemon-reload
gone
echo "ALL PASSED"
