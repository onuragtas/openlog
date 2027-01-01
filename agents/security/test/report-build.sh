#!/bin/sh
# The step of docs/guide/program-origin.md for any CI. OPENLOG_URL, OPENLOG_BUILD_KEY, JOB, BUILD, COMMIT, FILES.
set -eu
list=$(for f in $FILES; do printf '{"path":"%s","sha256":"%s"},' "$f" "$(sha256sum "$f" | cut -d ' ' -f 1)"; done)
printf '{"job":"%s","build":"%s","commit":"%s","artifacts":[%s]}' "$JOB" "$BUILD" "$COMMIT" "${list%,}" |
  curl -fsS "$OPENLOG_URL/api/v1/security/builds" -H "Authorization: Bearer $OPENLOG_BUILD_KEY" -H 'Content-Type: application/json' --data-binary @-
