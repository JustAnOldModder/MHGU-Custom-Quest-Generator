#!/usr/bin/env bash
# Builds the plugin and the maker and puts the release together: dist/Custom Quest/ and
# dist/Custom_Quest_<version>.zip (the version is the maker's, maker/server.go).
# The release holds no quests, so that copying it over an older version keeps everyone's own. --with-quests adds
# the 18 EX hunts in mod/romfs (the ones 1.4 came with).
# Needs: Rust with cargo-mhgu-forge (cargo install cargo-mhgu-forge), Go 1.22 or later, zip.
set -euo pipefail
cd "$(dirname "$0")"
version=$(sed -n 's/^const version = "\(.*\)"/\1/p' maker/server.go)
out="dist/Custom Quest"
rm -rf "$out" "dist/Custom_Quest_$version.zip"
mkdir -p "$out/romfs/nativeNX/plugins"

(cd plugin && RUSTC_BOOTSTRAP=1 cargo forge build --release)
cp plugin/custom_quests.nro "$out/romfs/nativeNX/plugins/cq.nro"

(cd maker && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -trimpath -buildvcs=false -ldflags "-H windowsgui -s -w" -o "../$out/Custom Quest Maker.exe" .)

if [ "${1:-}" = "--with-quests" ]; then cp -r mod/romfs/. "$out/romfs/"; fi
cp mod/README.txt "$out/README.txt"
sed 's/$/\r/' LICENSE > "$out/LICENSE.txt"
sed 's/$/\r/' THIRD_PARTY_NOTICES.txt > "$out/THIRD_PARTY_NOTICES.txt"

(cd dist && zip -r -X -9 -q "Custom_Quest_$version.zip" "Custom Quest")
md5sum "$out/romfs/nativeNX/plugins/cq.nro" "$out/Custom Quest Maker.exe" "dist/Custom_Quest_$version.zip"
