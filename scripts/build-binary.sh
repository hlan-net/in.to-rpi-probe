#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export CGO_ENABLED=0 GOOS=linux
case "${1:-}" in
  armhf) export GOARCH=arm GOARM=6; output=linux-armv6 ;;
  arm64) export GOARCH=arm64; output=linux-arm64 ;;
  amd64) export GOARCH=amd64; output=linux-amd64 ;;
  *) echo "Use armhf, arm64 or amd64" >&2; exit 1 ;;
esac
mkdir -p "dist/$output"
go build -mod=mod -trimpath -ldflags="-s -w" -o "dist/$output/in.to-rpi-probe" .
