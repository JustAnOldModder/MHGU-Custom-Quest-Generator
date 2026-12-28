#!/usr/bin/env bash
# Builds the plugin and the maker and puts the releases together in dist/ (the version is the maker's, maker/server.go):
#   Custom_Quest_<version>.zip               Windows
#   Custom_Quest_<version>_Linux.zip         Linux x86-64, the Steam Deck included
#   Custom_Quest_<version>_Linux_ARM64.zip   Linux ARM64 (cerroverb's fork of MHGURecomp)
#   Custom_Quest_<version>_macOS.zip         macOS, Apple silicon and Intel (mhvuze's fork)
# Only the maker differs: the plugin is the same file everywhere. GitHub runs this on every push to main and to a
# release-* branch (.github/workflows/build.yml).
# The releases hold no quests, so that copying one over an older version keeps everyone's own. --with-quests adds
# the 18 EX hunts in mod/romfs (the ones 1.4 came with).
# Needs: Rust with cargo-mhgu-forge (cargo install cargo-mhgu-forge), Go 1.22 or later, zip.
set -euo pipefail
cd "$(dirname "$0")"
version=$(sed -n 's/^const version = "\(.*\)"/\1/p' maker/server.go)
rm -rf dist

(cd plugin && RUSTC_BOOTSTRAP=1 cargo forge build --release)

# maker <system> <processor> <file> [link flags]
maker() {
  (cd maker && CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -buildvcs=false -ldflags "${4:-} -s -w" -o "$3" .)
}

for platform in windows linux linux-arm64 macos; do
  out="$PWD/dist/$platform/Custom Quest"
  mkdir -p "$out/romfs/nativeNX/plugins"
  cp plugin/custom_quests.nro "$out/romfs/nativeNX/plugins/cq.nro"
  if [ "${1:-}" = "--with-quests" ]; then cp -r mod/romfs/. "$out/romfs/"; fi
  cp mod/README.txt "$out/README.txt"
  sed 's/$/\r/' LICENSE > "$out/LICENSE.txt"
  sed 's/$/\r/' THIRD_PARTY_NOTICES.txt > "$out/THIRD_PARTY_NOTICES.txt"
  case $platform in
    windows) zipfile="Custom_Quest_$version.zip"
      maker windows amd64 "$out/Custom Quest Maker.exe" "-H windowsgui" ;;
    linux) zipfile="Custom_Quest_${version}_Linux.zip"
      maker linux amd64 "$out/Custom Quest Maker" ;;
    linux-arm64) zipfile="Custom_Quest_${version}_Linux_ARM64.zip"
      maker linux arm64 "$out/Custom Quest Maker" ;;
    macos) zipfile="Custom_Quest_${version}_macOS.zip"
      maker darwin arm64 "$out/Custom Quest Maker"
      maker darwin amd64 "$out/Custom Quest Maker (Intel)" ;;
  esac
  (cd "dist/$platform" && zip -r -X -9 -q "../$zipfile" "Custom Quest")
done

(cd dist && md5sum ./*.zip | sed 's# \./# #' > MD5SUMS.txt)
md5sum "dist/windows/Custom Quest/romfs/nativeNX/plugins/cq.nro" "dist/windows/Custom Quest/Custom Quest Maker.exe"
cat dist/MD5SUMS.txt
