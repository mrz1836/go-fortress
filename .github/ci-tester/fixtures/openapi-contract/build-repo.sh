#!/usr/bin/env bash
# ------------------------------------------------------------------------------------
#  build-repo.sh (Guardian fixture: openapi-contract)
#
#  Builds the throwaway git repository that an openapi-contract job checks. act copies
#  the fixture into the job without git history, so each job generates its own:
#
#    commit 1 (base):   go.mod + specs/<base spec>.yaml           -> api/openapi.yaml
#    commit 2 (change): specs/<head spec>.yaml                    -> api/openapi.yaml
#                       extras/<extra file> (optional, any count) -> <extra file>
#
#  Usage: bash build-repo.sh <base spec> <head spec> [<extra file>...]
#         (spec names without .yaml; extra files are names in extras/, committed at
#         the repository root)
#
#  Writes REPO_DIR (the repository) and MAGE_X_BASE_REF (the base commit) to
#  $GITHUB_ENV, so `magex openapi:breaking` in its default pr-base mode compares
#  exactly the two commits.
#
#  Maintainer: @mrz1836
# ------------------------------------------------------------------------------------
set -euo pipefail

if [[ $# -lt 2 ]]; then
  echo "usage: bash build-repo.sh <base spec> <head spec> [<extra file>...]" >&2
  exit 2
fi

fixture_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# An explicit template keeps macOS mktemp in $TMPDIR too, so the script also runs locally
repo_dir="$(mktemp -d "${TMPDIR:-/tmp}/openapi-contract.XXXXXX")/repo"

# copy_spec copies specs/<name>.yaml to the repository's api/openapi.yaml.
copy_spec() {
  if [[ ! -f "$fixture_dir/specs/$1.yaml" ]]; then
    echo "::error::No spec named '$1' in specs/"
    exit 1
  fi
  cp "$fixture_dir/specs/$1.yaml" "$repo_dir/api/openapi.yaml"
}

# commit_all commits everything in the repository.
commit_all() {
  git -C "$repo_dir" add --all
  git -C "$repo_dir" commit --quiet --no-gpg-sign --message "$1"
}

mkdir -p "$repo_dir/api"
git -C "$repo_dir" init --quiet --initial-branch=main
git -C "$repo_dir" config user.name "Guardian Fixture"
git -C "$repo_dir" config user.email "guardian-fixture@example.invalid"

cp "$fixture_dir/go.mod" "$repo_dir/"
copy_spec "$1"
commit_all "Add the OpenAPI spec ($1)"
base_commit=$(git -C "$repo_dir" rev-parse HEAD)

copy_spec "$2"
for extra in "${@:3}"; do
  if [[ ! -f "$fixture_dir/extras/$extra" ]]; then
    echo "::error::No file named '$extra' in extras/"
    exit 1
  fi
  cp "$fixture_dir/extras/$extra" "$repo_dir/$extra"
done
commit_all "Change the OpenAPI spec ($2)"

echo "Built $repo_dir: base commit ${base_commit:0:12} holds $1, HEAD $(git -C "$repo_dir" rev-parse --short=12 HEAD) holds $2"
git -C "$repo_dir" diff --stat "$base_commit" HEAD

{
  echo "REPO_DIR=$repo_dir"
  echo "MAGE_X_BASE_REF=$base_commit"
} >> "$GITHUB_ENV"
