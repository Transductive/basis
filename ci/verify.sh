#!/usr/bin/env bash
# Only an ephemeral GitHub runner may discard the builder cache.
set -euo pipefail
[[ ${RUNNER_ENVIRONMENT:-} == github-hosted && ${RUNNER_OS:-} == Linux ]]
: "${RUNNER_TEMP:?}"
cache=$(mktemp -d "$RUNNER_TEMP/basis.XXXXXXXX")
export TRIVY_CACHE_DIR="$cache/trivy"

space() {
  local free
  free=$(df -Pm . | awk 'END {print $4}')
  printf '%s — %s MiB free\n' "$1" "$free" | tee -a "$GITHUB_STEP_SUMMARY"
  if (( free < $2 )); then
    docker system df
    echo "::error::Insufficient disk space for $1 (need $2 MiB)"
    exit 1
  fi
}

# Catch short-lived spikes as well as recording each phase boundary.
while true; do df -Pm . | awk 'END {print $4}'; sleep 10; done >"$cache/space" &
monitor=$!
cleanup() {
  local status=$? log
  kill "$monitor" 2>/dev/null || true
  awk 'NR==1 || $1<min {min=$1} END {print "Lowest sampled free space: " min " MiB"}' "$cache/space" | tee -a "$GITHUB_STEP_SUMMARY"
  rm -rf -- "$cache"
  if (( status != 0 )); then
    for log in dist/tests/*/*.log dist/audit/*/*.log; do
      [[ -f $log ]] || continue
      echo "::group::$log"
      tail -n 50 "$log"
      echo "::endgroup::"
    done
  fi
}
trap cleanup EXIT

space "Build and test" 8192
mise run test
docker builder prune --all --force
space "Trivy" 5632
mise run --skip-deps scan
rm -rf -- "$TRIVY_CACHE_DIR"
space "Dive and OSV" 4608
# The runner processes one archive at a time and removes it after each image.
XDG_CACHE_HOME="$cache/osv" mise run --skip-deps audit
rm -rf -- "$cache/osv"
space "Validate image IDs and compact reports" 512
mise run --skip-deps ci:bundle
rm -rf -- dist/scan dist/audit
space "Registry upload" 512
