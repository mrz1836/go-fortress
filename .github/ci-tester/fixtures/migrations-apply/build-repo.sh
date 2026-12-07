#!/usr/bin/env bash
# ------------------------------------------------------------------------------------
#  build-repo.sh (Guardian fixture: migrations-apply)
#
#  Builds the throwaway git repository that a migrations-apply job checks. act copies
#  the fixture into the job without git history, so each job generates its own:
#
#    commit 1, tag v0.1.0: go.mod, go.sum, cmd/migrate, migrations/release/*.sql
#    commit 2 (HEAD):      migrations/<head set>/*.sql
#
#  (migrations land in db/migrations/, where cmd/migrate reads them). A head set adds
#  new migrations, or, with a file name that v0.1.0 already has, edits a released one.
#  With no MAGE_X_MIGRATE_BASE_REF set, `magex migrations:apply` upgrades from v0.1.0,
#  the latest release tag below HEAD.
#
#  Usage: bash build-repo.sh "<head set>"
#
#  Writes REPO_DIR (the repository) to $GITHUB_ENV.
#
#  Maintainer: @mrz1836
# ------------------------------------------------------------------------------------
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "usage: bash build-repo.sh \"<head set>\"" >&2
  exit 2
fi

fixture_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repo_dir="$(mktemp -d)/repo"

# copy_set copies every migrations/<set>/*.sql file into the repository.
copy_set() {
  if ! compgen -G "$fixture_dir/migrations/$1/*.sql" >/dev/null; then
    echo "::error::No migrations in set '$1'"
    exit 1
  fi
  cp "$fixture_dir/migrations/$1"/*.sql "$repo_dir/db/migrations/"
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

cp "$fixture_dir/go.mod" "$fixture_dir/go.sum" "$repo_dir/"
cp -R "$fixture_dir/cmd" "$repo_dir/"
copy_set release
commit_all "Release v0.1.0"
git -C "$repo_dir" -c tag.gpgSign=false tag --annotate v0.1.0 --message "v0.1.0"

copy_set "$1"
commit_all "Change the migrations after v0.1.0"

echo "Built $repo_dir: v0.1.0 at $(git -C "$repo_dir" rev-parse --short=12 v0.1.0^{commit}), HEAD at $(git -C "$repo_dir" rev-parse --short=12 HEAD)"
echo "REPO_DIR=$repo_dir" >> "$GITHUB_ENV"
