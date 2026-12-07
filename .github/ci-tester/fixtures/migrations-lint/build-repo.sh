#!/usr/bin/env bash
# ------------------------------------------------------------------------------------
#  build-repo.sh (Guardian fixture: migrations-lint)
#
#  Builds the throwaway git repository that a migrations-lint job lints. act copies the
#  fixture into the job without git history, so each job generates its own:
#
#    commit 1 (base):   go.mod + migrations/<base set>/*.sql   -> db/migrations/
#    commit 2 (change): migrations/<change set>/*.sql          -> db/migrations/
#
#  Usage: bash build-repo.sh "<base sets>" "<change sets>"   (space-separated set names)
#
#  Writes REPO_DIR (the repository) and MAGE_X_BASE_REF (the base commit) to
#  $GITHUB_ENV, so `magex migrations:lint` in changed-only mode lints exactly the files
#  commit 2 added. Migration file names are deliberately not printed: the scenarios
#  look for them in magex's output.
#
#  Maintainer: @mrz1836
# ------------------------------------------------------------------------------------
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "usage: bash build-repo.sh \"<base sets>\" \"<change sets>\"" >&2
  exit 2
fi

fixture_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repo_dir="$(mktemp -d)/repo"

# copy_sets copies every migrations/<set>/*.sql file into the repository.
copy_sets() {
  local set
  for set in $1; do
    if ! compgen -G "$fixture_dir/migrations/$set/*.sql" >/dev/null; then
      echo "::error::No migrations in set '$set'"
      exit 1
    fi
    cp "$fixture_dir/migrations/$set"/*.sql "$repo_dir/db/migrations/"
  done
}

# commit_all commits everything in the repository without printing file names.
commit_all() {
  git -C "$repo_dir" add --all
  git -C "$repo_dir" commit --quiet --no-gpg-sign --message "$1"
}

mkdir -p "$repo_dir/db/migrations"
git -C "$repo_dir" init --quiet --initial-branch=main
git -C "$repo_dir" config user.name "Guardian Fixture"
git -C "$repo_dir" config user.email "guardian-fixture@example.invalid"

cp "$fixture_dir/go.mod" "$repo_dir/"
copy_sets "$1"
commit_all "Add base migrations"
base_commit=$(git -C "$repo_dir" rev-parse HEAD)

copy_sets "$2"
commit_all "Add new migrations"

base_count=$(git -C "$repo_dir" ls-tree --name-only "$base_commit" db/migrations/ | wc -l | tr -d ' ')
change_count=$(git -C "$repo_dir" diff --name-only "$base_commit" HEAD | wc -l | tr -d ' ')
echo "Built $repo_dir: base commit ${base_commit:0:12} holds $base_count migration(s); the next commit adds $change_count"

{
  echo "REPO_DIR=$repo_dir"
  echo "MAGE_X_BASE_REF=$base_commit"
} >> "$GITHUB_ENV"
