#!/bin/sh
# Builds the Kiln a release bundles for one nsgo target into a directory of the app's resources, with Kiln's license and its dependencies' notices beside it, as Apache-2.0 and their licenses ask of a redistribution.
#
# usage:
#   tools/kiln.sh <target> <dir>   Build the Kiln linked in go.mod (or KILN_COMMIT) into <dir>
#   tools/kiln.sh commit           Print the linked Kiln version (or KILN_COMMIT)
#   tools/kiln.sh sync [commit]    Update go.mod to the latest Kiln on main (or [commit]) and regenerate skills
#
# By default the bundled Kiln matches the github.com/nsgo-dev/kiln-app/apps/kiln version in go.mod, so the CLI, embedded 3D renderer and generated skills stay in sync.
# Set KILN_COMMIT to build another commit from KILN_REPO instead; KILN_SRC names where it is checked out ($TMPDIR/kiln-app by default).
set -eu

KILN_MOD=github.com/nsgo-dev/kiln-app/apps/kiln
KILN_REPO=https://github.com/nsgo-dev/headless-kiln

linked_version() {
	go list -m -f '{{.Version}}' "$KILN_MOD"
}

linked_dir() {
	go mod download "$KILN_MOD"
	go list -m -f '{{.Dir}}' "$KILN_MOD"
}

if [ $# -ge 1 ] && [ "$1" = sync ]; then
	[ $# -le 2 ] || { echo "usage: $0 sync [commit]" >&2; exit 2; }
	rev=${2:-}
	if [ -z "$rev" ]; then
		rev=$(git ls-remote "$KILN_REPO" refs/heads/main | cut -f1)
		[ -n "$rev" ] || { echo "$0: found no main branch at $KILN_REPO" >&2; exit 1; }
	fi
	echo "$0: syncing $KILN_MOD to $rev" >&2
	go get "$KILN_MOD@$rev"
	go generate ./cmd/scenra/models
	echo "$0: synced to $(linked_version); run 'go tool nsgo check && go tool nsgo test' to review any new Kiln capabilities" >&2
	exit 0
fi

linked=$(linked_version)
spec=${KILN_COMMIT:-$linked}

# tools/kiln.sh commit prints the Kiln version or commit the build takes.
if [ $# -eq 1 ] && [ "$1" = commit ]; then
	echo "$spec"
	exit 0
fi
[ $# -eq 2 ] || { echo "usage: $0 <target> <dir> | $0 commit | $0 sync [commit]" >&2; exit 2; }
echo "$0: Kiln at $spec" >&2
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

if [ "$spec" = "$linked" ]; then
	kiln_mod_dir=$(linked_dir)
	license_file="$kiln_mod_dir/LICENSE"
	source_label="$KILN_MOD $linked"
else
	src=${KILN_SRC:-${TMPDIR:-/tmp}/kiln-app}
	# A checkout at another commit is moved, never removed, so a kiln-app clone of the user's keeps its work, and checkout refuses to overwrite its changes.
	if [ "$(git -C "$src" rev-parse HEAD 2>/dev/null || true)" != "$spec" ]; then
		if [ ! -e "$src" ]; then
			git init -q "$src"
		elif [ "$(git -C "$src" rev-parse --show-toplevel 2>/dev/null || true)" != "$(cd "$src" && pwd -P)" ]; then
			echo "$0: $src is not a git checkout to fetch kiln-app into" >&2
			exit 1
		fi
		git -C "$src" fetch -q --depth 1 "$KILN_REPO" "$spec"
		git -C "$src" checkout -q --detach FETCH_HEAD
	fi
	kiln_mod_dir="$src/apps/kiln"
	license_file="$src/LICENSE"
	source_label="$KILN_REPO at $spec"
fi

# Only what an earlier target left is removed, so the directory's other resources stay.
mkdir -p "$out"
out=$(cd "$out" && pwd)
rm -f "$out/kiln" "$out/kiln.exe" "$out/kiln-LICENSE.txt" "$out/kiln-NOTICES.txt"

# Kiln needs a newer Go than the app may pin; auto fetches it as go does by default.
[ "${GOTOOLCHAIN:-local}" = local ] && GOTOOLCHAIN=auto
export GOTOOLCHAIN GOOS=$goos GOARCH=$goarch CGO_ENABLED=0
cd "$kiln_mod_dir"
go build -trimpath -buildvcs=false -ldflags='-s -w' -o "$out/$exe" ./cmd/kiln
cp "$license_file" "$out/kiln-LICENSE.txt"

# The notices of every module linked into this target's Kiln, and Go's own, each license file under its module's path; listed first, as a pipeline would hide go list failing.
modules=$(go list -deps -f '{{with .Module}}{{.Path}} {{.Version}} {{.Dir}}{{end}}' ./cmd/kiln)
{
	echo "Kiln ($source_label) is licensed under the Apache License 2.0, in kiln-LICENSE.txt. It includes the following software."
	echo "$modules" | sort -u |
		while read -r path version dir; do
			[ "$path" = "$KILN_MOD" ] && continue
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
	go_license="$(go env GOROOT)/LICENSE"
	[ -f "$go_license" ] || go_license="$(go env GOROOT)/../LICENSE"
	cat "$go_license"
} >"$out/kiln-NOTICES.txt"
