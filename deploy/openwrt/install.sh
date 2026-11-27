#!/bin/sh
# Run from the extracted bundle on OpenWrt. Configuration is provisioned once.
set -e

case "$#" in
    0) ;;
    2) for file in "$@"; do
           [ -f "$file" ] && [ -s "$file" ] && [ -r "$file" ] || {
               echo "Cannot read configuration file: $file" >&2; exit 1;
           }
       done ;;
    *) echo "Usage: $0 [discord-config.json database-config.json]" >&2; exit 2 ;;
esac
[ "$(id -u)" = 0 ] && [ -r /etc/openwrt_release ] && [ -x /sbin/procd ] || {
    echo "Run this installer as root on OpenWrt." >&2; exit 1;
}
bundle=$(CDPATH= cd "$(dirname "$0")" && pwd)
root=$(uci -q get liulianbot.main.root) || root=/opt/liulianbot
case "$root" in
    /?*) ;;
    *) echo "Set liulianbot.main.root to an absolute service directory." >&2; exit 1 ;;
esac
"$bundle/liulianbot" version

umask 022
mkdir -p "$root/bin" "$root/discord-part" "$root/shared/database" "$root/shared/r6/runtime"
stage=$(mktemp -d "$root/.install-XXXXXX")
init_stage=
cleanup() {
    [ -z "$init_stage" ] || rm -f "$init_stage"
    rm -r "$stage"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM
umask 077
cp "$bundle/liulianbot" "$bundle/maplist.json" "$bundle/operatorlist.json" "$stage/"
chmod 755 "$stage/liulianbot"
chmod 644 "$stage/maplist.json" "$stage/operatorlist.json"
init_stage=$(mktemp /etc/init.d/.liulianbot-XXXXXX)
cat "$bundle/liulianbot.init" > "$init_stage"
chmod 755 "$init_stage"

. /lib/functions.sh
gid=$(group_add_next liulianbot)
user_exists liulianbot || user_add liulianbot "" "$gid"
[ "$(id -u liulianbot)" != 0 ] && [ "$gid" != 0 ] || { echo "Expected a dedicated service account." >&2; exit 1; }
chown liulianbot:liulianbot "$root/discord-part" "$root/shared/r6/runtime"
chmod 700 "$root/discord-part" "$root/shared/r6/runtime"

provision() {
    local src="$1" dest="$2" owner="$3" mode="$4"
    if [ -e "$dest" ] || [ -L "$dest" ]; then return 0; fi
    cat "$src" > "$stage/config.new"
    chown "$owner:liulianbot" "$stage/config.new"
    chmod "$mode" "$stage/config.new"
    # Linking publishes the complete file and refuses to overwrite a concurrent edit.
    ln "$stage/config.new" "$dest"
    rm "$stage/config.new"
}
if [ "$#" -eq 2 ]; then
    provision "$1" "$root/discord-part/config.json" liulianbot 600
    provision "$2" "$root/shared/database/config.json" root 640
fi
mv "$stage/maplist.json" "$stage/operatorlist.json" "$root/shared/r6/"
mv "$stage/liulianbot" "$root/bin/liulianbot"
mv "$init_stage" /etc/init.d/liulianbot
init_stage=
echo "Installed LiuLianBot in $root."
