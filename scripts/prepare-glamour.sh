#!/bin/sh
# Prepares a copy of glamour whose formatToken fills its format with strings.ReplaceAll
# instead of text/template. text/template looks methods up by name at run time, so the
# linker keeps every exported method in the program; without it the binary is about 3 MB
# smaller. Builds use the result through -modfile=.build/go.mod.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

module=github.com/charmbracelet/glamour
go mod download "$module"
source=$(go list -m -f '{{.Dir}}' "$module")

rm -rf .build
mkdir -p .build
cp -R "$source" .build/glamour
chmod -R u+w .build/glamour

if ! patch -p1 --no-backup-if-mismatch -s -F0 -d .build/glamour <scripts/glamour.patch; then
	echo "prepare-glamour: scripts/glamour.patch does not apply to $module as the repository now uses it." >&2
	echo "glamour changed, so the patch needs updating." >&2
	exit 1
fi

cp go.mod .build/go.mod
cp go.sum .build/go.sum
go mod edit -modfile=.build/go.mod -replace "$module=./.build/glamour"
