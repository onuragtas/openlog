#!/bin/sh
# Runs in the container of run.sh.
set -eu
export LC_ALL=C DEBIAN_FRONTEND=noninteractive
umask 022
repo=/srv/repo
arch=$(dpkg --print-architecture)
. /etc/os-release
case $ID in ubuntu) origin=Ubuntu ;; *) origin=Debian ;; esac
old=24.2.8-1ubuntu1~24.04.1
new=25.2.8-0ubuntu0.24.04.4

deb() { # name version [source] [depends]
	d=$(mktemp -d)
	chmod 755 "$d"
	mkdir "$d/DEBIAN"
	{
		printf 'Package: %s\nVersion: %s\nArchitecture: %s\nMaintainer: Test <test@example.com>\nDescription: test\n' "$1" "$2" "$arch"
		[ -z "${3:-}" ] || echo "Source: $3"
		[ -z "${4:-}" ] || echo "Depends: $4"
	} > "$d/DEBIAN/control"
	mkdir -p "$repo/pool"
	dpkg-deb --build -Zgzip "$d" "$repo/pool/$1_$2.deb" > /dev/null
	rm -rf "$d"
}
suite() { # name, a line for each package, lines for the release; then the packages as name_version
	dir=$repo/dists/$1
	list=main/binary-$arch/Packages
	suite=$1 field=$2 release=$3
	shift 3
	mkdir -p "$dir/main/binary-$arch"
	for p in "$@"; do
		dpkg-deb -f "$repo/pool/$p.deb"
		[ -z "$field" ] || echo "$field"
		printf 'Filename: pool/%s.deb\nSize: %s\nSHA256: %s\n\n' "$p" "$(stat -c %s "$repo/pool/$p.deb")" "$(sha256sum "$repo/pool/$p.deb" | cut -d' ' -f1)"
	done > "$dir/$list"
	{
		printf 'Origin: %s\nSuite: %s\nCodename: %s\nArchitectures: %s\nComponents: main\nDate: %s\n' "$origin" "$suite" "$suite" "$arch" "$(date -Ru)"
		printf "$release"
		printf 'SHA256:\n %s %s %s\n' "$(sha256sum "$dir/$list" | cut -d' ' -f1)" "$(stat -c %s "$dir/$list")" "$list"
	} > "$dir/Release"
}
says() { # what the output of a command has to contain
	want=$1
	shift
	out=$("$@" 2>&1 < /dev/null) || true
	case $out in
	*"$want"*) echo "ok: $* → $want" ;;
	*)
		echo "FAILED: $* does not say \"$want\":"
		echo "$out"
		exit 1
		;;
	esac
}

deb libglapi-mesa $old mesa
deb libgbm1 $old mesa
deb libgbm1 $new mesa
deb libgl1-amber-dri 21.3.9-0ubuntu2 mesa-amber libglapi-mesa
for p in heldpkg phasedpkg; do deb $p 1.0-1; deb $p 1.0-2; done
deb behind 1.0-1
deb fromports 1.0-1
deb fromports 2.0-1~bpo1
suite release "" "" libglapi-mesa_$old libgbm1_$old libgl1-amber-dri_21.3.9-0ubuntu2 heldpkg_1.0-1 phasedpkg_1.0-1 behind_1.0-1 fromports_1.0-1
suite updates "" "" libglapi-mesa_$old libgbm1_$new heldpkg_1.0-2
suite phased "Phased-Update-Percentage: 0" "" phasedpkg_1.0-2
suite backports "" 'NotAutomatic: yes\nButAutomaticUpgrades: yes\n' fromports_2.0-1~bpo1

# The image tells apt to keep its lists compressed, which an ordinary host does not.
rm -rf /etc/apt/sources.list.d/* /etc/apt/apt.conf.d/docker-gzip-indexes
echo "deb [trusted=yes] copy:$repo release main" > /etc/apt/sources.list
apt-get -qq update
apt-get -qq install -y libgl1-amber-dri libgbm1 heldpkg phasedpkg behind fromports > /dev/null 2>&1
apt-mark hold heldpkg > /dev/null
for s in updates phased backports; do echo "deb [trusted=yes] copy:$repo $s main"; done >> /etc/apt/sources.list
apt-get -qq update
echo 0123456789abcdef0123456789abcdef > /etc/machine-id

out=$(/inventory.test -test.run TestAptAgrees -test.v) || { echo "$out"; exit 1; }
for want in "libglapi-mesa $old (mesa): candidate \"\", dropped in \"$new\", hold false" "libgbm1 $old (mesa): candidate \"$new\", dropped in \"\"" \
	'heldpkg 1.0-1 (heldpkg): candidate "1.0-2", dropped in "", hold true' 'phasedpkg 1.0-1 (phasedpkg): candidate "1.0-2"'; do
	case $out in
	*"$want"*) echo "ok: $want" ;;
	*) echo "FAILED: the agent does not say: $want"; echo "$out"; exit 1 ;;
	esac
done
for not in behind fromports; do
	case $out in *" $not 1.0-1"*) echo "FAILED: the agent says something about $not"; echo "$out"; exit 1 ;; esac
done

# What the commands of the work list do in each case (internal/vuln/commands.go).
says "libglapi-mesa is already the newest version" apt-get install --only-upgrade libglapi-mesa
says "libgl1-amber-dri libglapi-mesa" apt-get -s remove libglapi-mesa
says "Do you want to continue?" apt-get remove libglapi-mesa
says "The following held packages will be changed" apt-get install --only-upgrade heldpkg
says "Do you want to continue?" apt-get install --only-upgrade heldpkg
says "behind is already the newest version" apt-get install --only-upgrade behind
# Phasing holds back an upgrade of everything, and not a package that is named.
phasing="-o APT::Get::Never-Include-Phased-Updates=true"
case $(apt-get $phasing -s upgrade --with-new-pkgs) in *"Inst phasedpkg"*) echo "FAILED: apt-get upgrade installs the phased update"; exit 1 ;; esac
says "Inst phasedpkg [1.0-1] (1.0-2" apt-get $phasing -s install --only-upgrade phasedpkg
apt-get -qq remove -y libglapi-mesa > /dev/null 2>&1
says "no packages found" dpkg-query -W libglapi-mesa
