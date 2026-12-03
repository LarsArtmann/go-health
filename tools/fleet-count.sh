#!/usr/bin/env bash
# Counts the fleet's direct go-health consumers: one per git repository under
# $1 (default ~/projects), the first go.mod the repo declares (walk up from
# each go.mod to the nearest .git), that requires go-health without an
# "// indirect" marker. Bridge modules inside another repo (go-appkit/health,
# cqrs-htmx/health) are counted per module path and listed separately.
# Excludes go-health itself and its testdata. Stdlib tools only.
set -euo pipefail

root="${1:-$HOME/projects}"

count_repo() { # $1 label-prefix filter
  local label="$1"
  find "$root" -name go.mod -not -path '*/node_modules/*' -not -path "$root/go-health/*" -not -path '*/.git/*' 2>/dev/null |
    while read -r mod; do
      grep -Eq '^[[:space:]]+github\.com/larsartmann/go-health v' "$mod" || continue
      grep -Eq '^[[:space:]]+github\.com/larsartmann/go-health v[^ ]+[[:space:]]+// indirect' "$mod" && continue
      repo="$mod"
      while [ "$repo" != "$root" ] && [ ! -d "$repo/.git" ] && [ ! -f "$repo/.git" ]; do
        repo="$(dirname "$repo")"
      done
      case "$repo" in
        *-w3|*cqrs-htmx-issues) continue ;; # byte-identical review copies
      esac
      rel="${repo#"$root"/}"
      case "$rel" in
        go-health*) continue ;;
      esac
      echo "$rel"
    done | sort -u | grep -E "$label" | wc -l
}

repos="$(count_repo '.')"
bridges="$(count_repo '^(go-appkit|cqrs-htmx)$')"
echo "repos requiring go-health directly: $repos"
echo "  of which bridge hosts (go-appkit, cqrs-htmx): $bridges"
echo "  apps and libraries: $((repos - bridges))"
