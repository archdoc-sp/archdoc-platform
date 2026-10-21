#!/usr/bin/env sh
# Clones the archdoc repositories missing beside this one, so the three are siblings
# (WORKSPACE.md §1). Host and owner come from this repository's own remote, so an SSH alias
# such as git@github-edu:owner/… carries over to the siblings. Existing clones are left alone.
set -eu

here=$(cd "$(dirname "$0")/.." && pwd)
parent=$(dirname "$here")
origin=$(git -C "$here" remote get-url origin)
base=${origin%/*}   # git@host:owner, or https://host/owner

for repo in archdoc archdoc-platform archdoc-website; do
  if [ -d "$parent/$repo/.git" ]; then
    echo "present  $repo"
  else
    echo "cloning  $repo"
    git clone --quiet "$base/$repo.git" "$parent/$repo"
    git -C "$parent/$repo" switch --quiet develop 2>/dev/null || true
  fi
done
