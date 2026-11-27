#!/bin/sh
# Build a self-contained bundle on the Go build host.
set -eu

[ "$#" -eq 1 ] || { echo "Usage: $0 <OpenWrt DISTRIB_ARCH or Go architecture>" >&2; exit 2; }
case "$1" in
    x86_64|amd64) arch=amd64; export GOAMD64=v1 ;;
    aarch64*|arm64) arch=arm64; export GOARM64=v8.0 ;;
    i386*|i486*|i586*|i686*|386) arch=386; export GO386=softfloat ;;
    arm|arm_*|armv[567]*) arch=arm; export GOARM=5,softfloat ;;
    mips64el*|mips64le*) arch=mips64le; export GOMIPS64=softfloat ;;
    mips64|mips64_*) arch=mips64; export GOMIPS64=softfloat ;;
    mipsel*|mipsle*) arch=mipsle; export GOMIPS=softfloat ;;
    mips|mips_*) arch=mips; export GOMIPS=softfloat ;;
    riscv64*) arch=riscv64 ;;
    *) echo "Unsupported OpenWrt architecture: $1" >&2; exit 2 ;;
esac

root=$(CDPATH= cd "$(dirname "$0")/../.." && pwd)
cd "$root"
out="$root/build/openwrt"
mkdir -p "$out"
work=$(mktemp -d)
archive=
cleanup() {
    [ -z "$archive" ] || rm -f "$archive"
    rm -r "$work"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM
bundle="$work/liulianbot-openwrt"
mkdir "$bundle"
GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags='-s -w' \
    -o "$bundle/liulianbot" ./discord-part/cmd/liulianbot
cp deploy/openwrt/install.sh deploy/openwrt/liulianbot.init "$bundle/"
cp shared/r6/maplist.json shared/r6/operatorlist.json "$bundle/"
cp discord-part/default_config.json shared/database/config.example.json "$bundle/"
chmod 755 "$bundle" "$bundle/liulianbot" "$bundle/install.sh" "$bundle/liulianbot.init"
chmod 644 "$bundle"/*.json
archive=$(mktemp "$out/.bundle-XXXXXX")
tar -czf "$archive" -C "$work" liulianbot-openwrt
chmod 644 "$archive"
mv "$archive" "$out/liulianbot-linux-$arch.tar.gz"
archive=
printf '%s\n' "$out/liulianbot-linux-$arch.tar.gz"
