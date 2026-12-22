#!/usr/bin/env bash
# Build one release tarball: server, d2, lesson library, and the learner CLI for every OS.
#   bash deploy/package.sh VERSION OUTDIR     -> OUTDIR/VERSION.tgz
# Layout: bin/fromscratch-server bin/d2 content/ downloads/fromscratch-<os>-<arch>[.exe] downloads/SHA256SUMS
set -euo pipefail
cd "$(dirname "$0")/.."
V=${1:?version}; OUT=${2:?outdir}; W=$(mktemp -d); trap 'rm -r -- "$W"' EXIT
export CGO_ENABLED=0
mkdir -p "$W/bin" "$W/downloads" "$OUT"
LD="-s -w -X main.version=$V"
pids=()
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$LD" -o "$W/bin/fromscratch-server" ./backend/cmd/server & pids+=($!)
for t in windows/amd64 windows/arm64 linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  ext=; [ "${t%/*}" = windows ] && ext=.exe
  GOOS=${t%/*} GOARCH=${t#*/} go build -trimpath -ldflags "$LD" -o "$W/downloads/fromscratch-${t%/*}-${t#*/}$ext" ./cli/cmd/fromscratch & pids+=($!)
done
for p in "${pids[@]}"; do wait "$p"; done
install -m 0755 "$(command -v d2)" "$W/bin/d2"
cp -r content "$W/content"
(cd "$W/downloads" && sha256sum fromscratch-* > SHA256SUMS)
tar -C "$W" -czf "$OUT/$V.tgz.tmp" . && mv "$OUT/$V.tgz.tmp" "$OUT/$V.tgz"
ls -la "$OUT/$V.tgz"
