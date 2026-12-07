#!/usr/bin/env bash
# ------------------------------------------------------------------------------------
#  build-repo.sh (Guardian fixture: generate-drift)
#
#  Builds the throwaway git repository that a generate-drift job checks. act copies the
#  fixture into the job without git history, so each job generates its own, with one
#  commit that holds the fixture module (go.mod, version.go, version.txt, internal/gen,
#  and the generated file):
#
#    fresh: the module as it is here; the generated file matches version.txt
#    stale: version.txt bumped to 1.3.0 without regenerating, so the generated file
#           still holds 1.2.0 and `magex generate` rewrites it
#
#  Usage: bash build-repo.sh fresh|stale
#
#  Writes REPO_DIR (the repository) to $GITHUB_ENV. The generated file's name is
#  deliberately not printed: the scenarios look for it in magex's output.
#
#  Maintainer: @mrz1836
# ------------------------------------------------------------------------------------
set -euo pipefail

mode="${1:-}"
if [[ $# -ne 1 || ! "$mode" =~ ^(fresh|stale)$ ]]; then
  echo "usage: bash build-repo.sh fresh|stale" >&2
  exit 2
fi

# The version a stale build bumps version.txt to; the committed generated file holds
# the fixture's version.txt (1.2.0).
stale_version="1.3.0"

fixture_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# An explicit template keeps macOS mktemp in $TMPDIR too, so the script also runs locally
repo_dir="$(mktemp -d "${TMPDIR:-/tmp}/generate-drift.XXXXXX")/repo"

mkdir -p "$repo_dir"
git -C "$repo_dir" init --quiet --initial-branch=main
git -C "$repo_dir" config user.name "Guardian Fixture"
git -C "$repo_dir" config user.email "guardian-fixture@example.invalid"

cp "$fixture_dir/go.mod" "$fixture_dir"/*.go "$fixture_dir/version.txt" "$repo_dir/"
cp -R "$fixture_dir/internal" "$repo_dir/"

if [[ "$mode" == "stale" ]]; then
  # A version bump committed without running `magex generate`
  printf '%s\n' "$stale_version" > "$repo_dir/version.txt"
fi

git -C "$repo_dir" add --all
git -C "$repo_dir" commit --quiet --no-gpg-sign --message "Build the $mode generate-drift repository"

echo "Built $repo_dir ($mode): HEAD at $(git -C "$repo_dir" rev-parse --short=12 HEAD), version.txt holds $(cat "$repo_dir/version.txt")"
echo "REPO_DIR=$repo_dir" >> "$GITHUB_ENV"
