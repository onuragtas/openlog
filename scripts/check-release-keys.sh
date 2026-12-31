#!/usr/bin/env bash
# Fails when the installed fleet could not verify the release that is about to be built.
#
# Agents and updaters accept a manifest only when a key compiled into them signed it. So at least one of the keys
# that signed the latest stable release has to sign the next one too; otherwise every installation would refuse
# the update and need a reinstall (docs/operations/releasing.md, "Key rotation").
#
# Environment:
#   OPENLOG_RELEASE_SIGNING_KEY      base64 Ed25519 seed
#   OPENLOG_RELEASE_SIGNING_KEY_2    second seed during a rotation (optional)
#   OPENLOG_RELEASE_PUBLIC_KEYS      comma-separated base64 public keys compiled into the new binaries
#   OPENLOG_RELEASE_ALLOW_KEY_BREAK  "true": publish anyway (the fleet will be reinstalled)
#   PREVIOUS_SIG_URL                 manifest.json.sig of the latest stable release
# Only key ids are printed, never key material. Needs OpenSSL 1.1.1 or newer (Ed25519).
set -euo pipefail

fail() { echo "::error::$*"; exit 1; }

# key_id_of_public: raw 32-byte public key on stdin -> first 8 bytes of its SHA-256 (libs/release KeyID).
key_id_of_public() { openssl dgst -sha256 -binary | head -c 8 | od -An -tx1 | tr -d ' \n'; }

# key_id_of_seed: base64 seed on stdin -> key id. The seed goes through pipes, never through arguments; the
# printf is the PKCS#8 header of a raw Ed25519 seed.
key_id_of_seed() {
	{ printf '\060\056\002\001\000\060\005\006\003\053\145\160\004\042\004\040'; openssl base64 -d -A; } |
		openssl pkey -inform DER -pubout -outform DER | tail -c 32 | key_id_of_public
}

# shares <list a> <list b>: true when the space-separated lists have a key id in common.
shares() {
	local a b
	for a in $1; do for b in $2; do [ "$a" != "$b" ] || return 0; done; done
	return 1
}

[ -n "${OPENLOG_RELEASE_SIGNING_KEY:-}" ] || fail "secret OPENLOG_RELEASE_SIGNING_KEY is not set"
[ -n "${OPENLOG_RELEASE_PUBLIC_KEYS:-}" ] || fail "variable OPENLOG_RELEASE_PUBLIC_KEYS is not set"
[ -n "${PREVIOUS_SIG_URL:-}" ] || fail "PREVIOUS_SIG_URL is not set"

signing="$(printf '%s' "$OPENLOG_RELEASE_SIGNING_KEY" | tr -d ' \r\n' | key_id_of_seed)"
if [ -n "${OPENLOG_RELEASE_SIGNING_KEY_2:-}" ]; then
	second="$(printf '%s' "$OPENLOG_RELEASE_SIGNING_KEY_2" | tr -d ' \r\n' | key_id_of_seed)"
	signing="$signing $second"
fi

trusted=""
IFS=',' read -r -a publics <<<"$OPENLOG_RELEASE_PUBLIC_KEYS"
for p in "${publics[@]}"; do
	p="$(printf '%s' "$p" | tr -d ' \r\n')"
	[ -n "$p" ] || continue
	id="$(printf '%s' "$p" | openssl base64 -d -A | key_id_of_public)"
	trusted="${trusted:+$trusted }$id"
done
echo "signing keys: $signing; trusted by the new binaries: $trusted"

shares "$signing" "$trusted" ||
	fail "no signing key is in OPENLOG_RELEASE_PUBLIC_KEYS: the new binaries could not verify their own release"

sig="$(mktemp)"
trap 'rm -f "$sig"' EXIT
code="$(curl -sSL --retry 3 --max-time 60 -o "$sig" -w '%{http_code}' "$PREVIOUS_SIG_URL")"
if [ "$code" = 404 ]; then
	echo "no previous stable release: nothing to stay compatible with"
	exit 0
fi
[ "$code" = 200 ] || fail "cannot read the previous release's signature (HTTP $code): $PREVIOUS_SIG_URL"
previous="$(awk '$1 == "openlog-sig-v1" { printf "%s%s", sep, $2; sep = " " }' "$sig")"
[ -n "$previous" ] || fail "no signature lines in $PREVIOUS_SIG_URL"
echo "latest stable release was signed by: $previous"

if shares "$signing" "$previous"; then
	echo "ok: installed agents can verify this release"
elif [ "${OPENLOG_RELEASE_ALLOW_KEY_BREAK:-}" = true ]; then
	echo "::warning::installed agents will refuse this release and must be reinstalled (OPENLOG_RELEASE_ALLOW_KEY_BREAK=true)"
else
	fail "installed agents trust $previous and would refuse this release. During a rotation set the secret OPENLOG_RELEASE_SIGNING_KEY_2 to the previous key (docs/operations/releasing.md, Key rotation)"
fi
