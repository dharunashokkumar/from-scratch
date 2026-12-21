#!/bin/bash
# Build fromscratch/lab-k3s:dev. Needs internet (GitHub releases, Docker Hub).
# Big downloads go to $CACHE (never into the repo).
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
CACHE="${CACHE:-/var/cache/fromscratch/lab-k3s}"
mkdir -p "$CACHE"
cp "$HERE/Dockerfile" "$HERE/lab-entrypoint" "$HERE/lab-wait" "$HERE/images.txt" "$HERE/containerd-config-v3.toml.tmpl" "$CACHE/"
cd "$CACHE"
V=v1.32.9%2Bk3s1
[ -f k3s ] || curl -fsSL -o k3s "https://github.com/k3s-io/k3s/releases/download/$V/k3s"
[ -f k3s-airgap-images-amd64.tar.zst ] || curl -fsSL -o k3s-airgap-images-amd64.tar.zst \
  "https://github.com/k3s-io/k3s/releases/download/$V/k3s-airgap-images-amd64.tar.zst"
[ -f runc ] || curl -fsSL -o runc https://github.com/opencontainers/runc/releases/download/v1.3.3/runc.amd64
if [ ! -f helm ]; then id=$(docker create alpine/helm:3.19.0); docker cp "$id:/usr/bin/helm" ./helm; docker rm "$id" >/dev/null; fi
imgs=$(grep -v '^#' images.txt | grep .)
if [ ! -f lab-images.tar ]; then
  for i in $imgs; do docker pull -q --platform linux/amd64 "$i"; done
  docker save --platform linux/amd64 $imgs -o lab-images.tar
fi
docker build -t fromscratch/lab-k3s:dev .
