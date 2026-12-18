#!/bin/sh
set -eu
cd "$(dirname "$0")"
mkdir -p dist
go mod verify
go test -count=1 -v ./...
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64,arm64
for target in amd64 arm64; do
  case "$target" in
    amd64) name=x64 ;;
    arm64) name=ARM64 ;;
  esac
  GOOS=windows GOARCH="$target" CGO_ENABLED=0 go vet ./...
  GOOS=windows GOARCH="$target" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H windowsgui" -o "dist/JingPan-$name.exe" .
done
cp THIRD_PARTY_NOTICES.txt README.md dist/
cd dist
set -- JingPan-ARM64.exe JingPan-x64.exe
if command -v sha256sum >/dev/null 2>&1; then
  sha256sum "$@" > SHA256SUMS.txt
else
  shasum -a 256 "$@" > SHA256SUMS.txt
fi
if command -v zip >/dev/null 2>&1; then
  zip -q -X - "$@" README.md THIRD_PARTY_NOTICES.txt SHA256SUMS.txt > JingPan-Windows.zip.tmp
  mv JingPan-Windows.zip.tmp JingPan-Windows.zip
fi
