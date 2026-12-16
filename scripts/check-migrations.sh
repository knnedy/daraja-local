#!/bin/sh
# Fails when a migration from the latest release was edited, renamed or removed: installed
# copies update in place and would never rerun it. Change a table with a new migration.
set -eu
dir=internal/sql/migrations
tag=$(git describe --tags --abbrev=0 --match 'v*' 2>/dev/null) || { echo "no release tag; nothing to check"; exit 0; }
changed=$(git diff --name-only --diff-filter=MDR "$tag" -- "$dir" | grep '\.sql$' || true)
if [ -n "$changed" ]; then
	echo "These migrations shipped in $tag and must not change; add a new migration instead:"
	echo "$changed" | sed 's/^/  /'
	exit 1
fi
echo "migrations released in $tag are unchanged"
