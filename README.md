# LiuLianBot

[繁體中文（香港）](README_HK.md)

LiuLianBot is a Discord bot for Rainbow Six Siege communities. It handles event sign-ups and waitlists, map vetoes, temporary voice channels, self-assignable roles and guild audit logs. The bot is written in Go with [DiscordGo](https://github.com/bwmarrin/discordgo/tree/v0.29.0).

The bot and the companion `LiuLianWEB` website share a MySQL 8 database. The native Android client lives in `LiuLianApps` and connects to the website over HTTPS.

## Start the bot on Linux

1. Install Go 1.26 or newer. From the root of a fresh checkout, create the two private configuration files.

   ```sh
   (
     umask 077
     cp -n discord-part/default_config.json discord-part/config.json
     cp -n shared/database/config.example.json shared/database/config.json
   )
   ```

2. In `discord-part/config.json`, set `token` and add your Discord user ID to the empty `bot_owner` array. Enable **Server Members Intent** and **Message Content Intent** in the Discord Developer Portal, then add the bot to your server.
3. In `shared/database/config.json`, set the connection details for the website’s MySQL database. Start `LiuLianWEB` and let website migration `029` finish before starting the bot.
4. Build and start the bot, then check its status.

   ```sh
   bash start.sh start
   bash start.sh status
   ```

In Discord, try `/help`. A guild admin can run `/setupcheck` to check the log channels, voice permissions and self-role hierarchy.

To link a Windows PC, run `/toolbox link` with the official **LiuLian** bot and enter the private five-minute code in LiuLianToolBox. The desktop app connects to the official service automatically. [ToolBox setup and commands](docs/discord.md#liuliantoolbox)

## Guides

| Task | Guide |
| --- | --- |
| Run from source on Linux, macOS or Windows, verify releases and run tests | [Source installation and updates](docs/source-install.md) |
| Install a service on a router or Debian host | [OpenWrt](deploy/openwrt/README.md) · [Debian / systemd](deploy/systemd/README.md) |
| Set up guild logging, run an event or refresh R6 data | [Discord operations](docs/discord.md) · [Command arguments by permission](discord-part/tools/interaction_args.md) |
| Connect the bot and website to MySQL | [Shared database setup (繁體中文)](shared/database/README.md) |
| Connect or build the Android app | [Android setup (繁體中文)](https://github.com/LiuLianMagicBox/LiuLianApps) |

[Release notes](PATCH_NOTES.md) · [Privacy policy](PRIVACY_POLICY.md) · [Terms of service](TERMS_OF_SERVICE.md)

## License

This project is for personal and community use. All rights reserved.
