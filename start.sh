#!/usr/bin/env bash
set -euo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
cd "$root"
pidfile="$root/bot.pid"
command=${1:-start}

case "$command" in
    help|-h|--help) echo "Usage: $0 {build|start|stop|restart|status|help}"; exit 0 ;;
    build|start|stop|restart|status) ;;
    *) echo "Unknown command: $command" >&2; exit 2 ;;
esac

mkdir -p build
exec 9>build/manager.lock
flock 9

running() {
    [[ -f "$pidfile" ]] || return 1
    read -r pid < "$pidfile" || return 1
    [[ "$pid" =~ ^[1-9][0-9]*$ ]] && kill -0 "$pid" 2>/dev/null || return 1
    # A stale PID can have been reassigned. Recognize the old Python entry point
    # as well so the first upgrade can stop it with the normal manager command.
    local args
    args=$(ps -p "$pid" -o args=)
    [[ "$args" == *"$root/build/liulianbot"* || "$args" == *"$root/discord-part/main.py"* ]]
}

stop() {
    if ! running; then rm -f "$pidfile"; echo "Bot is stopped."; return; fi
    kill -TERM "$pid"
    for ((i=0; i<240; i++)); do
        if ! running; then rm -f "$pidfile"; echo "Bot stopped."; return; fi
        sleep 0.1
    done
    echo "Bot has not finished shutting down (PID $pid)." >&2
    return 1
}

check_config() {
    [[ -f "${DISCORD_CONFIG_PATH:-$root/discord-part/config.json}" && -f shared/database/config.json ]] || {
        echo "Configure the Discord bot and shared database first." >&2; return 1;
    }
}

prepare() {
    local stage
    stage=$(mktemp -d "$root/build/.start-XXXXXX")
    # Link on the destination filesystem. ACL-managed volumes can report a
    # zero mode to Go's cross-device copy even for writable directories.
    if ! GOTMPDIR="$stage" go build -mod=readonly -trimpath -o "$stage/liulianbot" ./discord-part/cmd/liulianbot ||
       ! chmod 755 "$stage/liulianbot"; then
        rm -rf -- "$stage"; return 1
    fi
    mv -- "$stage/liulianbot" "$root/build/liulianbot"
    rmdir -- "$stage"
}

launch() {
    local log
    mkdir -p logs
    log="logs/bot_$(date +%Y%m%d).log"
    LIULIAN_LOG_REDIRECT=1 nohup "$root/build/liulianbot" -root "$root" run </dev/null >>"$log" 2>&1 9>&- &
    echo "$!" > "$pidfile"
    sleep 2
    if ! running; then rm -f "$pidfile"; echo "Bot stopped during startup. See $log." >&2; return 1; fi
    echo "Bot started (PID $pid). Log: $log"
}

case "$command" in
    build) prepare ;;
    start) if running; then echo "Bot is already running (PID $pid)."; else check_config; prepare; launch; fi ;;
    stop) stop ;;
    restart) check_config; prepare; stop; launch ;;
    status) if running; then echo "Bot is running (PID $pid)."; else echo "Bot is stopped."; fi ;;
esac
