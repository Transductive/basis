#!/usr/bin/env bash
# Compare the checked-out merge result to its base, or the entire push to its previous tip.
# Disabling rename detection keeps the deleted source visible for code renamed into docs.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
docs=(
  ':(exclude,glob)**/*.md'
  ':(exclude,glob)docs/**/*.'{png,svg}
  ':(exclude,glob)site/**/*.'{css,html,js,png,jpg,svg,txt,woff2,scss}
  ':(exclude)site/zola.toml'
)

# Production tracks the last image input, even across multiple docs pushes.
# Changes to the routing itself still get full PR tests.
if [[ ${BASIS_RELEASE_PLAN:-} == true ]]; then
  docs+=(':(exclude).github/ci-scope.sh' ':(exclude).github/workflows/checks.yml'
         ':(exclude).github/workflows/pages.yml')
  revision=$(git rev-list -1 --first-parent HEAD -- . "${docs[@]}")
  echo "revision=${revision:-$(git rev-parse HEAD)}" >> "$GITHUB_OUTPUT"
fi

mode=full
if [[ "$GITHUB_EVENT_NAME" == pull_request ||
      ("$GITHUB_EVENT_NAME" == push && "$GITHUB_REF" == refs/heads/main) ]] &&
   [[ "$BASE_SHA" =~ ^[0-9a-f]{40}$ ]] && git cat-file -e "$BASE_SHA^{commit}" 2>/dev/null; then
  diff=(git diff --quiet --no-renames --ignore-submodules=none "$BASE_SHA" HEAD --)
  if "${diff[@]}" . "${docs[@]}"; then
    if "${diff[@]}" site; then
      # An empty diff is not evidence of a documentation-only change.
      if "${diff[@]}" .; then
        echo "Empty change set, running all checks"
      elif [[ $? == 1 ]]; then
        mode=docs
      fi
    elif [[ $? == 1 ]]; then
      mode=site
    fi
  fi
fi

echo "Validation scope: $mode"
echo "mode=$mode" >> "$GITHUB_OUTPUT"
