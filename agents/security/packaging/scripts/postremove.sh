#!/bin/sh
# openlog-security-agent postremove (deb postrm / rpm %postun).
#
# remove (deb "remove", rpm "0"): delete the program. The queue and the configuration are kept.
# purge (deb only): delete those too.
# Upgrades (deb "upgrade", rpm "1") change nothing. The account is kept, like those of the other packages.
set -e

ROOT=/opt/openlog/security-agent

case "$1" in
remove | 0)
	rm -rf "$ROOT"
	rmdir /opt/openlog 2>/dev/null || true
	if [ -d /run/systemd/system ]; then
		systemctl daemon-reload >/dev/null 2>&1 || true
	fi
	echo "openlog-security-agent: removed. openlog reports the sensor as silent until it is removed there too (Security, Sensors)."
	;;
purge)
	rm -rf "$ROOT" /etc/openlog-security-agent /var/lib/openlog-security-agent
	rmdir /opt/openlog 2>/dev/null || true
	;;
esac
exit 0
