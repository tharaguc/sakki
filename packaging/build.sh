#!/usr/bin/env bash
# 配布用のビルドを作る。
# 使い方: packaging/build.sh <バージョン（例: 0.1.1）> <出力先>
set -euo pipefail
version=$1
mkdir -p "$2"
out=$(cd "$2" && pwd)
cd "$(dirname "$0")/.."

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
for target in darwin_arm64 darwin_amd64 linux_arm64 linux_amd64; do
  dir="$work/$target"
  mkdir "$dir"
  CGO_ENABLED=0 GOOS=${target%_*} GOARCH=${target#*_} \
    go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$dir/sakki" ./cmd/sakki
  cp LICENSE README.md "$dir/"
  tar -czf "$out/sakki_${version}_$target.tar.gz" -C "$dir" sakki LICENSE README.md
done
cd "$out"
shasum -a 256 "sakki_${version}"_*.tar.gz >checksums.txt
