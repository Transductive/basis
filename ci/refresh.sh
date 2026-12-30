#!/usr/bin/env bash
# Probe the same pinned base and package requests as the runtime and tooling images.
set -euo pipefail

resolve() {
  local file base requests
  for file in containers/*/wolfi.Dockerfile; do
    base=$(awk '/^FROM cgr.dev\/chainguard\/wolfi-base@sha256:/ {print $2}' "$file")
    # Join continued RUN lines and combine the dev and ops requests.
    requests=$(sed -e ':again' -e '/\\$/ { N; s/\\\n/ /; b again; }' "$file" |
      sed -n 's/.*apk add --no-cache \([^;&]*\).*/\1/p')
    [[ -n $base && -n $requests ]] || return 1
    printf '%s\n' "$file"
    docker run --rm --platform linux/amd64 -e "REQUESTS=$requests" "$base" sh -ec '
      set -f
      apk update >/dev/null
      apk upgrade --simulate
      apk add --simulate --upgrade $REQUESTS
    ' || return 1
  done
}

# Roll over at 04:00 UTC so the 04:37 check refreshes advisory data even
# when no package versions changed. A missed check catches up next hour.
day=$(( ($(date -u +%s) - 4 * 3600) / 86400 ))
if plan=$(resolve) && [[ -n $plan ]]; then
  digest=$(printf '%s\n' "$plan" | LC_ALL=C sort | sha256sum | cut -d' ' -f1)
  printf '%s %s %s\n' "$day" "${GITHUB_SHA:?}" "$digest"
else
  echo "Cannot resolve Wolfi packages. Running full verification." >&2
  exit 1
fi
