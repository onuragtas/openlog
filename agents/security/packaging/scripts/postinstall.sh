#!/bin/sh
# openlog-security-agent postinstall (deb postinst / rpm %post).
#
# Arguments: deb "configure <old-version>" (old version empty on first install); rpm "1" (install) or "2" (upgrade).
set -e

UNIT=openlog-security-agent.service
first_install=0
case "$1" in
configure) [ -n "$2" ] || first_install=1 ;;
1) first_install=1 ;;
2) ;;
*) exit 0 ;; # abort-upgrade, abort-remove, …: leave everything as it is
esac

if command -v systemctl >/dev/null 2>&1; then
	if [ -d /run/systemd/system ]; then
		systemctl daemon-reload >/dev/null 2>&1 || true
	fi
	if [ "$first_install" = 1 ]; then
		systemctl enable "$UNIT" >/dev/null 2>&1 || true
	fi
	if [ -d /run/systemd/system ]; then
		if [ "$first_install" = 1 ]; then
			systemctl start "$UNIT" || true
			if [ ! -f /etc/openlog-infra-agent/config.yaml ]; then
				echo "openlog-security-agent: it needs openlog-infra-agent on this host, whose license key, endpoint and host key it uses; install that first, then run: systemctl restart $UNIT"
			fi
		else
			systemctl try-restart "$UNIT" || true
		fi
	fi
	echo "openlog-security-agent: this service can read every file and sees every process on this host (CAP_DAC_READ_SEARCH, CAP_SYS_PTRACE, CAP_BPF, CAP_PERFMON); it sends hashes and never contents"
else
	echo "openlog-security-agent: systemd not found; run /opt/openlog/security-agent/openlog-security-agent under your service manager"
fi
exit 0
