#!/usr/bin/env bash
# Fail if anything staged mentions a term from the private word list.
#
# The word list itself is NEVER committed: naming the things you are hiding is
# its own leak. Keep the terms one per line in .private-terms, which .gitignore
# covers, or point MLV_PRIVATE_TERMS somewhere outside the repo.
set -euo pipefail

list="${MLV_PRIVATE_TERMS:-.private-terms}"
if [ ! -f "$list" ]; then
  echo "no private word list at $list, skipping" >&2
  exit 0
fi

files=$(git diff --cached --name-only --diff-filter=ACM)
[ -z "$files" ] && exit 0

status=0
while IFS= read -r term; do
  [ -z "$term" ] && continue
  case "$term" in \#*) continue ;; esac
  if hits=$(printf '%s\n' "$files" | xargs -r grep -riln -- "$term" 2>/dev/null); then
    echo "private term found in:" >&2
    printf '  %s\n' "$hits" >&2
    status=1
  fi
done < "$list"

[ "$status" -eq 0 ] || echo "commit blocked. remove the terms above, or edit $list." >&2
exit "$status"
