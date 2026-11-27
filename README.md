# LiuLianBot

The bot can run under a dedicated systemd account on Debian. [Deployment guide](deploy/systemd/README.md)

LiuLianBot runs the Discord bot and provides the Android client. The bot uses Go 1.26 and MySQL 8. Website deployment, frontend and API documentation live in the companion `LiuLianWEB` repository. [DiscordGo v0.29.0](https://github.com/bwmarrin/discordgo/tree/v0.29.0)

### Discord bot

- Rainbow Six Siege map, operator, and map-information commands
- Configurable roller channels with role-based random selection
- Temporary private voice channels with ownership transfer and automatic cleanup
- Guild event logging for messages, voice states, members, channels, roles, and guild changes
- Audit-log attribution for channel and role changes, member moderation, server edits and forced voice moves

- Per-guild language selection for English and Traditional Chinese (`zh_TW`)
- Hierarchical permissions for bot owners, bot admins, guild owners, guild admins, and users
- Prefix commands and automatically registered slash commands backed by the same handlers
- Signed Git updates compiled on the deployment host

## Events and match setup

Use `/events` with a page number to browse upcoming events. `/eventjoin` confirms a seat or returns a waitlist position. `/eventleave` frees a seat or leaves the queue. The oldest waiter gets the next seat and a Discord DM if their website account is linked. All three clients display the updated registration.

Use `/mapveto` with two captains and a playlist. The first captain starts, then the two alternate banning one of five maps until one remains. A veto expires after five minutes of inactivity. Guild admins can run `/setupcheck` to identify missing log targets, voice permissions and self-role hierarchy problems.

### Upgrade and release verification

Stop the old Discord bot, start the companion website and let migration `029` finish against the shared database, then start the updated bot. Check announcements marked `review` in the website or Android admin panel against Discord before confirming delivery or rescheduling.

The updater verifies the fetched commit before installing it. Obtain the release signers file from the maintainer, compare the ED25519 fingerprint through a trusted channel, then install it outside the checkout. Run these commands as the bot's service account from the repository root. `release-allowed-signers` below is the verified copy.

```bash
awk '{print $3, $4}' release-allowed-signers | ssh-keygen -lf -
# SHA256:IspRLrnUuooCabLGz2zRJAvrcMDZ5axfJjtkIC7OLEY
install -d -m 700 "$HOME/.config/liulianbot"
install -m 600 release-allowed-signers "$HOME/.config/liulianbot/allowed_signers"
git config --local gpg.ssh.allowedSignersFile "$HOME/.config/liulianbot/allowed_signers"
git fetch origin master
git verify-commit FETCH_HEAD
```

The published public key is in `docs/release-allowed-signers`. On Windows, copy the verified file outside the checkout and set `gpg.ssh.allowedSignersFile` to its absolute path. The deployment host only needs the public signers file. Sign subsequent release commits with `git commit -S` using a trusted release key.

### 1. Configure the Discord bot

Create `discord-part/config.json` from the template. Set `token` to the bot token and replace the example Discord user IDs with real IDs. To share this file with the website, set `DISCORD_CONFIG_PATH` to its absolute path in both services. Enable the **Server Members** and **Message Content** intents for the bot in the Discord Developer Portal.

```bash
cp discord-part/default_config.json discord-part/config.json
```

On Windows PowerShell:

```powershell
Copy-Item discord-part\default_config.json discord-part\config.json
```

Important bot settings:

| Setting | Purpose |
|---|---|
| `token` | Discord bot token |
| `prefix` | Prefix for text commands; defaults to `>` |
| `bot_owner` | Your own Discord user IDs with full bot access; the template starts empty |
| `bot_admin` | Discord user IDs with cross-guild administration access |
| `guild_admins` | Optional per-guild administrator IDs |
| `activity` | Displayed Discord activity |
| `logging_level` | `INFO` records Discord login, who requested each command and its outcome. The default `WARNING` records warnings such as permission denials and also errors. Restart the bot after changing the level. |
| `updater` | `github_repo`, `branch`, optional `github_token` for private repositories, and `auto_restart` |

#### Administrative audit logging

Use `>setlogchannel all #channel` for a common destination or select a category such as `channelaction`. The bot checks recent audit entries for the actor, including permission-overwrite changes and forced moves between voice channels. Grant **View Audit Log** to its role. When Discord has not yet published an entry, the bot retries for about five seconds and records the event with an unknown actor if the lookup expires.

Edited-message logs link to the original message. Deleted-message logs include attachment names and URLs. Bulk deletions show up to 20 cached message previews and the number omitted. Member join and leave logs show the guild total at the time of the event.

### 2. Configure the shared database

Both the bot and website read MySQL settings from `shared/database/config.json`. Create it from the tracked template, then replace the example credentials.

```bash
cp shared/database/config.example.json shared/database/config.json
```

On Windows PowerShell:

```powershell
Copy-Item shared\database\config.example.json shared\database\config.json
```

The loader accepts both `mysql_config` and `mysql`. The template uses the following structure.

```json
{
  "mysql_config": {
    "host": "localhost",
    "port": 3306,
    "user": "liulianbot",
    "password": "replace-me",
    "database": "discordbot",
    "charset": "utf8mb4"
  }
}
```

Point both repositories at the same MySQL database. On first deployment, start LiuLianWEB and let it apply website migration `029`. The bot checks this prerequisite, then applies any outstanding bot migrations from `001` through `012`. Existing migration ledgers and records are reused.

### 3. Build and run the bot

Install Go 1.26 or newer, Git and OpenSSH on the deployment host. From the repository root, use the Linux process manager to build and start the bot. Use `bash start.sh build` to compile without starting Discord. The manager also accepts `status`, `stop` and `restart`. Logs go to `logs/bot_YYYYMMDD.log`.

```bash
bash start.sh start
```

For a foreground service on Linux or macOS, build and launch the supervisor directly.

```bash
mkdir -p build
GOTMPDIR="$PWD/build" go build -mod=readonly -trimpath -o build/liulianbot ./discord-part/cmd/liulianbot
chmod 755 build/liulianbot
./build/liulianbot run
```

On Windows PowerShell, run the following from the checkout.

```powershell
New-Item -ItemType Directory -Force build | Out-Null
go build -mod=readonly -trimpath -o build/liulianbot.exe ./discord-part/cmd/liulianbot
.\build\liulianbot.exe run
```

The owner command `>update` requires a clean checkout. It verifies the fetched commit, compiles it in a separate Git worktree, then fast-forwards the checkout and records the executable under `build/releases/`. A failed verification or build leaves the running bot available. With `auto_restart` disabled, the requesting owner can restart immediately or defer until the next launch. To roll back, stop the bot, check out a previously verified revision, rebuild it and start it using that revision’s instructions.

### Run on OpenWrt

The default installation directory is `/opt/liulianbot`. To use another persistent location, add the following section to `/etc/config/liulianbot` before installation. The service account needs permission to traverse the parent directory.

```uci
config service 'main'
    option root '/srv/liulianbot'
```

The router needs outbound access to Discord, a CA bundle and access to the shared MySQL database after website migration `029`. Set the database host to an address reachable from the router.

Read `DISTRIB_ARCH` from the router's `/etc/openwrt_release`. On the build host, run the following with that value. The example builds an ARM64 bundle.

```sh
sh deploy/openwrt/build.sh aarch64_cortex-a53
```

Copy the resulting archive from `build/openwrt/` to `/tmp/liulianbot.tar.gz` on the router. Supply the paths to the two private configuration files on first install. The bundle includes example JSON files.

```sh
stage=$(mktemp -d)
tar -xzf /tmp/liulianbot.tar.gz -C "$stage"
sh "$stage/liulianbot-openwrt/install.sh" /path/to/discord-config.json /path/to/database-config.json
/etc/init.d/liulianbot enable
/etc/init.d/liulianbot restart
/etc/init.d/liulianbot status
logread -e liulianbot
```

The service runs under the `liulianbot` account. The installer preserves both live configuration files and `shared/r6/runtime/`. If the website manages bot settings, link `discord-part/config.json` in the installation directory to the same writable file on a shared mount. To upgrade a binary installation, build the new revision, run its installer with no arguments and restart the service. The in-Discord source updater requires Git, a writable checkout, trusted release signers and a Go toolchain on the device.

### Rainbow Six data

The bot loads `maplist.json` and `operatorlist.json` from `shared/r6/runtime/` where available. Each dataset falls back independently to its tracked copy in `shared/r6/`. `>r6update` refreshes both from Ubisoft. The standalone command is `./build/liulianbot r6 all`. Use `r6 maps` or `r6 operators` to refresh just one dataset. Only validated downloads replace the active files. The Discord command applies its changes immediately. Restart the bot to load files updated by a separate CLI process.

If the previous bot updated the tracked JSON files on your deployment, copy the versions you want to keep into `shared/r6/runtime/` before upgrading. Back up any local changes and reconcile the checkout before using `>update`.

## Discord commands

The default prefix is `>`. Prefix commands and slash commands share the same handlers.
Slash registration reads `discord-part/tools/interaction_args.json`. After changing an option, regenerate the argument reference with `go run ./discord-part/cmd/liulianbot commands > discord-part/tools/interaction_args.md`. Use `>help` or the Discord command picker for examples.

| Access level | Commands |
|---|---|
| User | `>help`, `>getlang`, `>r6maproll`, `>r6opsroll`, `>getr6mapinfo`, `>roller`, `>roles`, `>role`, `>mypermissions`, `>listguildadmins`, `>transfervoice`, `>link`, `>events`, `>eventjoin`, `>eventleave`, `>eventteams`, `>mapveto` |
| Guild admin | `>setlang`, `>setlogchannel`, `>setprivatevoice`, `>setupvoice`, `>removeprivatevoice`, `>setrollerchannel`, `>setrollermode`, `>setselfrole`, `>removeselfrole`, `>announce`, `>setupcheck` |
| Guild owner | `>addguildadmin`, `>removeguildadmin`, `>guildpermissions` |
| Bot owner | `>addadmin`, `>removeadmin`, `>getinfo`, `>getserverlist`, `>r6update`, `>update` |


## Integration and checks

Run the Go checks from the repository root. The MySQL integration tests create and drop isolated schemas when `LIULIANBOT_TEST_MYSQL` contains a test-server DSN.

```bash
go build ./...
go vet ./...
go test ./...
go test -race ./...
```

CI builds and tests the bot on Linux and Windows and runs the race detector against MySQL 8.4 on Linux. [Android setup](android-part/README.md) · [Shared database configuration](shared/database/README.md)

## License

This project is for personal and community use. All rights reserved.
