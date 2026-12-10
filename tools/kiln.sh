#!/bin/sh
# Builds the Kiln a release bundles for one nsgo target into a directory of the app's resources, with Kiln's license and its dependencies' notices beside it, as Apache-2.0 and their licenses ask of a redistribution.
#
# usage: tools/kiln.sh <target> <dir>, such as tools/kiln.sh macos_arm64 cmd/scenra/resources/bin
#
# KILN_SRC names where kiln-app is checked out, $TMPDIR/kiln-app by default; it is fetched at KILN_COMMIT when it holds another commit.
set -eu

# The kiln-app commit every release bundles, which a change here moves; kiln-app has no releases to pin instead.
KILN_COMMIT=043452c7ffc8a926a70bceff2bdd9448a3df92ab
KILN_REPO=https://github.com/nsgo-dev/headless-kiln

[ $# -eq 2 ] || { echo "usage: $0 <target> <dir>" >&2; exit 2; }
target=$1
out=$2

case $target in
macos_arm64) goos=darwin goarch=arm64 ;;
macos_x64) goos=darwin goarch=amd64 ;;
windows_x64) goos=windows goarch=amd64 ;;
windows_arm64) goos=windows goarch=arm64 ;;
linux_x64) goos=linux goarch=amd64 ;;
linux_arm64) goos=linux goarch=arm64 ;;
*) echo "$0: no Kiln for target $target" >&2; exit 2 ;;
esac
exe=kiln
[ "$goos" = windows ] && exe=kiln.exe

src=${KILN_SRC:-${TMPDIR:-/tmp}/kiln-app}
# A checkout at another commit is moved, never removed, so a kiln-app clone of the user's keeps its work, and checkout refuses to overwrite its changes.
if [ "$(git -C "$src" rev-parse HEAD 2>/dev/null || true)" != "$KILN_COMMIT" ]; then
	if [ ! -e "$src" ]; then
		git init -q "$src"
	elif [ "$(git -C "$src" rev-parse --show-toplevel 2>/dev/null || true)" != "$(cd "$src" && pwd -P)" ]; then
		echo "$0: $src is not a git checkout to fetch kiln-app into" >&2
		exit 1
	fi
	git -C "$src" fetch -q --depth 1 "$KILN_REPO" "$KILN_COMMIT"
	git -C "$src" checkout -q --detach FETCH_HEAD
fi

# Only what an earlier target left is removed, so the directory's other resources stay.
mkdir -p "$out"
out=$(cd "$out" && pwd)
rm -f "$out/kiln" "$out/kiln.exe" "$out/kiln-LICENSE.txt" "$out/kiln-NOTICES.txt"

# Kiln needs a newer Go than the app may pin; auto fetches it as go does by default.
[ "${GOTOOLCHAIN:-local}" = local ] && GOTOOLCHAIN=auto
export GOTOOLCHAIN GOOS=$goos GOARCH=$goarch CGO_ENABLED=0
cd "$src/apps/kiln"
go build -trimpath -buildvcs=false -ldflags='-s -w' -o "$out/$exe" ./cmd/kiln
cp "$src/LICENSE" "$out/kiln-LICENSE.txt"

# The notices of every module linked into this target's Kiln, and Go's own, each license file under its module's path; listed first, as a pipeline would hide go list failing.
modules=$(go list -deps -f '{{with .Module}}{{.Path}} {{.Version}} {{.Dir}}{{end}}' ./cmd/kiln)
{
	echo "Kiln ($KILN_REPO at $KILN_COMMIT) is licensed under the Apache License 2.0, in kiln-LICENSE.txt. It includes the following software."
	echo "$modules" | sort -u |
		while read -r path version dir; do
			[ "$path" = github.com/nsgo-dev/kiln-app/apps/kiln ] && continue
			found=
			for f in "$dir"/LICENSE* "$dir"/LICENCE* "$dir"/COPYING* "$dir"/NOTICE*; do
				[ -f "$f" ] || continue
				found=1
				printf '\n================================================================\n%s %s: %s\n\n' "$path" "$version" "$(basename "$f")"
				cat "$f"
			done
			[ -n "$found" ] || { echo "$0: $path has no license file to credit" >&2; exit 1; }
		done
	printf '\n================================================================\nGo %s: LICENSE\n\n' "$(go env GOVERSION)"
	cat "$(go env GOROOT)/LICENSE"
} >"$out/kiln-NOTICES.txt"
