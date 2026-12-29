#!/usr/bin/env bash
# Build this fork and install it over the local tele.exe (Windows, Git Bash).
#   scripts/quoc-build.sh --build-only   test and build, install nothing
#   scripts/quoc-build.sh                test, build, install, restart the daemon
# Close open tele windows afterwards and start them again.
# Upgrading: git fetch upstream --tags && git merge upstream/main, then run this.
set -euo pipefail
cd "$(dirname "$0")/.."

export GOTOOLCHAIN=auto CGO_ENABLED=0
dir="$(cygpath -u "$LOCALAPPDATA")/Programs/tele"
base="$(git log -1 --format=%s --grep='^chore: release v' | sed 's/^chore: release v//')"
out="$(cygpath -m "$TEMP")/tele-new.exe"

go test ./internal/app/ ./internal/ui/...
go build -ldflags "-s -w -X github.com/sorokin-vladimir/tele/internal/version.Version=${base}-quoc" -o "$out" ./cmd/tele/
"$out" --version

if [ "${1:-}" = "--build-only" ]; then
  rm -f "$out"
  exit 0
fi

# A running exe can be renamed but not overwritten.
rm -f "$dir"/tele-prev*.exe 2>/dev/null || true
mkdir -p "$dir"
[ -f "$dir/tele.exe" ] && mv "$dir/tele.exe" "$dir/tele-prev-$$.exe"
mv "$out" "$dir/tele.exe"

pid="$("$dir/tele.exe" daemon status 2>/dev/null | grep -oE 'pid [0-9]+' | grep -oE '[0-9]+' || true)"
[ -n "$pid" ] && powershell -NoProfile -Command "Stop-Process -Id $pid -Force; Start-Sleep 2"
powershell -NoProfile -Command "Start-Process -WindowStyle Hidden '$(cygpath -w "$dir/tele.exe")' -ArgumentList 'daemon'"
sleep 8
"$dir/tele.exe" daemon status | head -5
