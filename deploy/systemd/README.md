# Run LiuLianBot as a Debian systemd service

[Project home](../../README.md) · [Example systemd unit](liulianbot.service)

The unit runs `/srv/liulianbot/bin/liulianbot` as the `liulianbot` user. It starts at boot, restarts after failures and sends output to the system journal. Git and the Go toolchain are needed on the build host. [Source installation and release verification](../../docs/source-install.md)

## Prepare the runtime

From the root of a verified checkout, run `bash start.sh build` as the build user. Prepare `discord-part/config.json` and `shared/database/config.json` for this deployment. Point the database config at the website’s MySQL 8 database and let `LiuLianWEB` apply migration `029` before starting the bot. [Configuration](../../README.md#start-the-bot-on-linux)

For a first installation, run the following as root from the same checkout. Keep the checkout separate from `/srv/liulianbot`.

```sh
runtime=/srv/liulianbot
id -u liulianbot >/dev/null 2>&1 || adduser --system --group --no-create-home --home "$runtime" liulianbot
install -d -m 0755 "$runtime/bin" "$runtime/shared/r6"
install -d -o liulianbot -g liulianbot -m 0700 "$runtime/discord-part" "$runtime/shared/r6/runtime"
install -d -o root -g liulianbot -m 0750 "$runtime/shared/database"
install -m 0755 build/liulianbot "$runtime/bin/liulianbot"
install -m 0644 shared/r6/maplist.json shared/r6/operatorlist.json "$runtime/shared/r6/"
install -o liulianbot -g liulianbot -m 0600 discord-part/config.json "$runtime/discord-part/config.json"
install -o root -g liulianbot -m 0640 shared/database/config.json "$runtime/shared/database/config.json"
```

If the website manages guild settings, give its designated `GUILD_CONFIG_WRITER` and the bot access to the same writable Discord configuration directory. Permissions must allow both services to read the replacement file after a settings update.

## Enable the service

Stop any earlier bot instance before starting this one so only one instance delivers announcements. Run as root from the repository root.

```sh
install -m 0644 deploy/systemd/liulianbot.service /etc/systemd/system/liulianbot.service
systemctl daemon-reload
systemd-analyze verify /etc/systemd/system/liulianbot.service
systemctl enable --now liulianbot
systemctl status liulianbot
journalctl -u liulianbot -n 50 --no-pager
```

## Upgrade or roll back

Build the verified revision in the source checkout. Stop the service with `systemctl stop liulianbot`, install the new executable and bundled R6 JSON files, then run `systemctl start liulianbot`. Keep the two live configuration files and downloaded `shared/r6/runtime/` data. The Discord `>update` command applies to source checkouts.

For a rollback, stop the service and back up current data. Reconcile any writes since the migration before restarting the previous verified version.
