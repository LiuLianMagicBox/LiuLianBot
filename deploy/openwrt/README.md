# Run LiuLianBot on OpenWrt

[Project home](../../README.md) · [繁體中文（香港）](README_HK.md)

Build the bundle on a machine with Go 1.26 or newer. The router runs the compiled bot under `procd` as the `liulianbot` account. It needs a CA certificate bundle, outbound access to Discord and a connection to the shared MySQL 8 database. Start `LiuLianWEB` and let website migration `029` finish first. [Shared database setup](../../shared/database/README.md)

## Build for the router

On the router, read the architecture from its release file.

```sh
grep '^DISTRIB_ARCH=' /etc/openwrt_release
```

On the build host, run the script from a verified checkout. Replace the ARM64 example below with the router’s `DISTRIB_ARCH` value. The script prints the resulting archive path under `build/openwrt/`. [Release verification](../../docs/source-install.md#verify-and-apply-signed-updates)

```sh
sh deploy/openwrt/build.sh aarch64_cortex-a53
```

## Install and start

1. Transfer the archive to `/tmp/liulianbot.tar.gz` on the router. Prepare the two private JSON files with the bot token, owner ID and database connection details. Use a database host the router can reach. [Discord template](../../discord-part/default_config.json) · [Database template](../../shared/database/config.example.json)
2. The installer defaults to `/opt/liulianbot`. To use another persistent location, add the section below to `/etc/config/liulianbot` before installation. The service account must be able to traverse the parent directory.

   ```uci
   config service 'main'
       option root '/srv/liulianbot'
   ```

3. As root on the router, extract the bundle and run the installer. Replace the example file paths with the actual private configuration paths.

   ```sh
   stage=$(mktemp -d)
   tar -xzf /tmp/liulianbot.tar.gz -C "$stage"
   sh "$stage/liulianbot-openwrt/install.sh" /path/to/discord-config.json /path/to/database-config.json
   /etc/init.d/liulianbot enable
   /etc/init.d/liulianbot restart
   /etc/init.d/liulianbot status
   logread -e liulianbot
   ```

If the website manages guild settings, point the installed `discord-part/config.json` at the same writable file on the shared mount. Both services need access to the containing directory for atomic replacements.

## Upgrade a binary installation

Build the desired revision and extract its archive into a fresh staging directory on the router as above. Run `sh "$stage/liulianbot-openwrt/install.sh"` with no arguments, then `/etc/init.d/liulianbot restart`. The installer keeps the live configuration files and `shared/r6/runtime/`. Use `logread -e liulianbot` to check startup. For a source checkout with Git and Go on the device, follow the [signed update procedure](../../docs/source-install.md#verify-and-apply-signed-updates).
