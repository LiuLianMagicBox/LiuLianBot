# Debian / systemd deployment

The example unit runs the bot under a dedicated `liulianbot` account.
Runtime files are in `/srv/liulianbot`, with the executable at `bin/liulianbot`,
Discord settings at `discord-part/config.json`, database settings at
`shared/database/config.json`, and downloaded R6 data under `shared/r6/runtime`.
Keep the source checkout separate from the runtime.
The Discord source updater requires a Git checkout and Go toolchain and is not
available in this binary-only runtime. Build and install a verified release to
update it, preserving both private configuration files and R6 runtime data.

Configure the database host and port in the private database configuration. Start the companion website and let it apply the shared schema migrations before starting the bot. Stop the previous bot instance during a migration so only one instance delivers announcements.

Install the service after creating the service account and copying the runtime:

```sh
install -m 644 liulianbot.service /etc/systemd/system/liulianbot.service
chown -R liulianbot:liulianbot /srv/liulianbot
chmod 700 /srv/liulianbot/discord-part /srv/liulianbot/shared/database
chmod 600 /srv/liulianbot/discord-part/config.json /srv/liulianbot/shared/database/config.json
systemctl daemon-reload
systemd-analyze verify /etc/systemd/system/liulianbot.service
systemctl enable --now liulianbot
systemctl status liulianbot
journalctl -u liulianbot -n 50 --no-pager
```

If the website manages guild settings, mount the Discord configuration directory read/write so its single
`GUILD_CONFIG_WRITER` can publish guild-language changes. The shared directory
must remain accessible to both services after atomic configuration replacement.
The systemd service restarts the bot after failures and at boot. Database or
network startup failures are retried; logs go to the system journal.

To roll back after a migration, stop the new instance and back up its current data. Restore or synchronize any new writes before starting the previous instance.
