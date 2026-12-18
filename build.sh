#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
export CGO_ENABLED=0 COPYFILE_DISABLE=1
mkdir -p build
build_one() {
  (cd Server && GOOS="$1" GOARCH="$2" go build -trimpath -buildvcs=false -ldflags="-s -w" -o "../build/$3" .)
}
if [[ "${1:-}" != release ]]; then
  build_one "$(go env GOOS)" "$(go env GOARCH)" DropStream
  exit 0
fi
# Packaging the universal launcher requires macOS and Xcode command line tools.
build_one darwin arm64 ds-arm64
build_one darwin amd64 ds-amd64
dest=build/DropStream.app/Contents
mkdir -p "$dest/MacOS" "$dest/Resources" build/Icon.iconset
cp packaging/Info.plist "$dest/"
swift packaging/Icon.swift build/icon.png
for n in 16 32 128 256 512; do
 for scale in 1 2; do
  suffix=""
  if [[ "$scale" == 2 ]]; then suffix="@2x"; fi
  sips -z "$((n*scale))" "$((n*scale))" build/icon.png --out "build/Icon.iconset/icon_${n}x${n}${suffix}.png" >/dev/null
 done
done
iconutil -c icns build/Icon.iconset -o "$dest/Resources/DropStream.icns"
lipo -create build/ds-{arm64,amd64} -output "$dest/MacOS/DropStream"
codesign --force -s - build/DropStream.app
codesign --verify --deep --strict build/DropStream.app
build_one linux amd64 DropStream
build_one windows amd64 DropStream.exe
cd build
for platform in macOS-universal Windows-x64 Linux-x64; do
 case "$platform" in
 macOS*) item=DropStream.app;;
 Windows*) item=DropStream.exe;;
 Linux*) item=DropStream;;
 esac
 cp ../LICENSE ../THIRD_PARTY_NOTICES.txt .
 zip -q -X -r "DropStream-$platform.zip" "$item" LICENSE THIRD_PARTY_NOTICES.txt -x '*/.DS_Store' '*/._*'
done
shasum -a 256 DropStream-*.zip > SHA256SUMS
