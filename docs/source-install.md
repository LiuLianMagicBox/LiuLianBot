# Run and update the bot from source

[Project home](../README.md) · [繁體中文（香港）](source-install_HK.md)

Run the commands below from the repository root. Go 1.26 or newer builds the bot. The source updater also needs Git and OpenSSH. The [Linux quick start](../README.md#start-the-bot-on-linux) covers the two private configuration files and website migration `029`.

## Discord settings

Edit `discord-part/config.json`. To let the website manage guild settings, set `DISCORD_CONFIG_PATH` in both services to the same writable file. Both services need access to its parent directory because configuration updates replace the file atomically. [Discord configuration template](../discord-part/default_config.json)

| Setting | Effect |
| --- | --- |
| `token`, `bot_owner` | Supply the bot token and your own Discord user ID. The owner list starts empty and accepts IDs as numbers or decimal strings. |
| `prefix`, `activity` | The default text prefix is `>`. The activity object controls what Discord displays on the bot’s profile. |
| `bot_admin`, `guild_admins` | Use `bot_admin` for cross-guild admins and `guild_admins` to assign admins to a particular guild. |
| `logging_level` | `WARNING` is the default and includes errors and permission denials. Use `INFO` to record Discord login, command requests and their outcomes. Restart the bot after changing the level. |
| `updater` | `github_repo` and `branch` select the source. The template points to `LiuLianMagicBox/LiuLianBot` on `master`. Set `github_token` for a private repository and `auto_restart` to restart immediately after a verified update. |

## Start from a checkout

On Linux, `bash start.sh build` compiles the executable without connecting to Discord. Use `bash start.sh start`, `status`, `stop` or `restart` to manage the background process. Its log is `logs/bot_YYYYMMDD.log`. The manager uses Bash and `flock`.

For a foreground process on Linux or macOS, prepare the configuration, then run the supervisor directly.

```sh
mkdir -p build
GOTMPDIR="$PWD/build" go build -mod=readonly -trimpath -o build/liulianbot ./discord-part/cmd/liulianbot
chmod 755 build/liulianbot
./build/liulianbot run
```

On Windows, create the settings in a fresh checkout with PowerShell.

```powershell
Copy-Item discord-part\default_config.json discord-part\config.json
Copy-Item shared\database\config.example.json shared\database\config.json
```

Fill in the Discord and MySQL settings and let the website finish migration `029`. Then build and run the supervisor.

```powershell
New-Item -ItemType Directory -Force build | Out-Null
go build -mod=readonly -trimpath -o build/liulianbot.exe ./discord-part/cmd/liulianbot
.\build\liulianbot.exe run
```

## Verify and apply signed updates

The repository includes the public release signer. Compare its ED25519 fingerprint with the fingerprint obtained independently from the maintainer. The published value is `SHA256:IspRLrnUuooCabLGz2zRJAvrcMDZ5axfJjtkIC7OLEY`. [Public signers file](release-allowed-signers)

```sh
awk '{print $3, $4}' docs/release-allowed-signers | ssh-keygen -lf -
```

After checking the fingerprint, run these commands as the account that runs the bot. On Windows, copy the verified file outside the checkout and set the same Git option to its absolute path.

```sh
install -d -m 700 "$HOME/.config/liulianbot"
install -m 600 docs/release-allowed-signers "$HOME/.config/liulianbot/allowed_signers"
git config --local gpg.ssh.allowedSignersFile "$HOME/.config/liulianbot/allowed_signers"
git fetch origin master
git verify-commit FETCH_HEAD
```

The owner command `>update` requires a clean, writable checkout. It verifies the commit, builds in a separate worktree and fast-forwards to the new revision. The supervisor loads the executable from `build/releases/` on restart. With the default `auto_restart: false`, the requesting owner can restart now or defer. If verification or compilation fails, the running bot continues on its current version. Maintainers sign release commits with `git commit -S`.

The public repository starts with its own Git history. To migrate an older installation with unrelated history, clone the public repository into a new directory. Bring across the private settings and `shared/r6/runtime/`, then stop the old instance before starting the new one. For a rollback, stop the bot, check out the previously verified revision, rebuild it and restart it. [Public repository](https://github.com/LiuLianMagicBox/LiuLianBot)

## Development checks

```sh
go build ./...
go vet ./...
go test ./...
go test -race ./...
```

Linux and Windows CI run the build, vet and unit tests. The Linux race job sets `LIULIANBOT_TEST_MYSQL` to run the integration tests against MySQL 8.4. The test account needs permission to create and drop isolated databases. [Database setup](../shared/database/README.md) · [Go CI workflow](../.github/workflows/ci.yml)
