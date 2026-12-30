#!/usr/bin/env bash
set -euo pipefail
[[ $GITHUB_REPOSITORY == Transductive/basis && $GITHUB_REF == refs/heads/main ]]
: "${GHCR_TOKEN:?}"
export DOCKER_CONFIG
DOCKER_CONFIG=$(mktemp -d "${RUNNER_TEMP:?}/basis-auth.XXXXXXXX")
trap 'rm -rf -- "$DOCKER_CONFIG"' EXIT
printf '%s' "$GHCR_TOKEN" | docker login ghcr.io -u "$GITHUB_ACTOR" --password-stdin
unset GHCR_TOKEN
prefix=ghcr.io/transductive/basis

stage() {
  local repo=$1 tag=$2 digest
  local target="$prefix/$repo:candidate-$tag"
  docker tag "basis/$repo:$tag" "$target"
  # The push response identifies this exact upload even if a tag later moves.
  digest=$(docker push "$target" | tee /dev/stderr | awk '$2=="digest:" {print $3}')
  [[ $digest =~ ^sha256:[a-f0-9]{64}$ ]]
  mkdir -p dist/digests
  printf '%s\n' "$digest" >"dist/digests/$repo-$tag"
}

promote() {
  local repo=$1 key=$2
  shift 2
  local digest tag actual
  digest=$(<"dist/digests/$repo-$key")
  [[ $digest =~ ^sha256:[a-f0-9]{64}$ ]]
  local args=()
  for tag in "$@"; do args+=(--tag "$prefix/$repo:$tag"); done
  docker buildx imagetools create --prefer-index=false "${args[@]}" "$prefix/$repo@$digest"
  for tag in "$@"; do
    actual=$(docker buildx imagetools inspect "$prefix/$repo:$tag" | awk '/^Digest:/ {print $2}')
    [[ $actual == "$digest" ]] || { echo "Digest mismatch for $repo:$tag" >&2; exit 1; }
  done
  echo "- $repo:$key · $digest" >>"$GITHUB_STEP_SUMMARY"
}

case "$1" in
  stage)
    file="dist/bundles/$2.json"
    repo=$(jq -er .Pair.Repository "$file")
    version=$(jq -er .Pair.Version "$file")
    expected=$(jq -er .Pair.Basis.ID "$file")
    for tag in "$version" "$version-wolfi"; do
      [[ $(docker image inspect "basis/$repo:$tag" --format '{{.Id}}') == "$expected" ]]
    done
    stage "$repo" "$version"
    ;;
  tools)
    stage dev local
    stage ops local
    ;;
  publish)
    for repo in dev ops; do promote "$repo" local latest; done
    for file in dist/bundles/*.json; do
      repo=$(jq -er .Pair.Repository "$file")
      version=$(jq -er .Pair.Version "$file")
      promote "$repo" "$version" "$version" "$version-wolfi"
      jq --arg digest "$(<"dist/digests/$repo-$version")" --arg date "$(date -u +%FT%TZ)" \
        '.Pair.Publication={Content:.Pair.Content,Digest:$digest,Published:$date}' "$file" >"$file.tmp"
      mv "$file.tmp" "$file"
    done
    ;;
  *) exit 2 ;;
esac
