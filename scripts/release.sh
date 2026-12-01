#!/usr/bin/env bash
# Bump the GoWeather version, tag it, and push so the Release workflow runs.
# Usage: ./scripts/release.sh [X.Y.Z] [--dry-run]
set -euo pipefail

cd "$(dirname "$0")/.."

fail() { echo "error: $*" >&2; exit 1; }

VERSION_ARG=""
DRY_RUN=0
for arg in "$@"; do
  case "$arg" in
    --dry-run) DRY_RUN=1 ;;
    -h|--help) echo "Usage: $0 [X.Y.Z] [--dry-run]"; exit 0 ;;
    *) VERSION_ARG="$arg" ;;
  esac
done

command -v go >/dev/null || fail "go is not installed"
[ -f go.mod ] || fail "run this script from the repository root"

branch=$(git rev-parse --abbrev-ref HEAD)
[ "$branch" = "main" ] || fail "expected branch main, got '$branch'"
[ -z "$(git status --porcelain)" ] || fail "working tree is not clean; commit or stash changes first"

git fetch origin main >/dev/null
[ "$(git rev-list --count origin/main..HEAD)" -eq 0 ] || fail "local main is ahead of origin/main; push first"
[ "$(git rev-list --count HEAD..origin/main)" -eq 0 ] || fail "local main is behind origin/main; pull first"

if [ -z "$VERSION_ARG" ]; then
  latest=$(git tag --list 'v*' --sort=-v:refname | head -n1 || true)
  if [ -n "$latest" ]; then
    IFS=. read -r major minor patch <<< "${latest#v}"
    VERSION="$major.$minor.$((patch + 1))"
  else
    VERSION="1.0.0"
  fi
else
  VERSION="${VERSION_ARG#v}"
fi

[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || fail "invalid version '$VERSION' (expected X.Y.Z)"
tag="v$VERSION"
[ -z "$(git tag --list "$tag")" ] || fail "tag '$tag' already exists"

date=$(date -u +%F)
file="internal/version/version.go"
sed -i.bak -E "s/Version[[:space:]]*=[[:space:]]*\"[^\"]*\"/Version   = \"$VERSION\"/" "$file"
sed -i.bak -E "s/BuildDate[[:space:]]*=[[:space:]]*\"[^\"]*\"/BuildDate = \"$date\"/" "$file"
rm -f "$file.bak"
gofmt -w "$file"

if [ "$DRY_RUN" -eq 1 ]; then
  echo "Dry run: would release $tag (built $date)"
  git --no-pager diff -- "$file"
  git checkout -- "$file"
  exit 0
fi

git add "$file"
if git diff --cached --quiet -- "$file"; then
  echo "Version file unchanged; skipping version commit."
else
  git commit -m "chore: bump version to $tag"
fi
git push origin main
git tag -a "$tag" -m "Release $tag"
git push origin "$tag"

echo "Released $tag - watch https://github.com/SMHO179/GoWeather/actions"
