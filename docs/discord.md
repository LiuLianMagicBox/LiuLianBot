# Using LiuLianBot in Discord

[Project home](../README.md) · [繁體中文（香港）](discord_HK.md)

`/help` and `>help` show the available commands. The default text prefix is `>`. Slash and prefix commands use the same handlers. A guild admin can set the server language with `/setlang` (`en` or `zh_TW`). The command reference lists every option and groups commands by the access they require. [Command arguments by permission](../discord-part/tools/interaction_args.md)

## LiuLianToolBox

Run `/toolbox link` with the official **LiuLian** bot for a private, single-use code. Enter the code within five minutes in the desktop app's Discord Bot Config. The app connects only to the official service. Use `/toolbox unlink` to revoke one of your PCs and `/toolbox alarm` to schedule an alarm. The `contact`, `message` and `receipt` subcommands handle idle replies and mailbox delivery. Choose `toolbox` as the `command` argument to `/help` to see the syntax for all six.

With idle replies enabled, a member who joins or moves into an idle user's voice channel receives the configured reply by DM. The bot must be in the guild, not in the voice channel. Leaving and rejoining does not trigger another DM from the same idle user until a new idle period.

If the idle user has an enabled, verified mailbox, their voice notice and `/toolbox contact` reply open a five-minute window. Every private message is forwarded immediately while the owner remains idle; sending does not restart the timer. If several recipients are possible, reply to the specific voice notice or use `/toolbox message`. Guild chat is never forwarded. Attachments are delivered as files (up to 10 files, 10 MiB each, 16 MiB combined). Above the size limit, the bot sends the original text, filenames and expiring Discord links instead, and tells the sender.

The standard bot registers the group on Discord login. Its desktop API listens on `127.0.0.1:48750` by default. The official gateway forwards desktop requests from `https://www.liulian.dev/toolbox/v1/` to the bot. ToolBox stores persistent state in `toolbox_state` using the bot's existing MySQL connection. Back up the database and the legacy JSON file before upgrading. On first start, the bot imports the existing `discord-part/toolbox-state.json` (or configured `stateFile`); once initialized, only MySQL is authoritative. To change the listener or grant idle and mailbox access, copy the template to `discord-part/toolbox.json` or set `LIULIAN_TOOLBOX_CONFIG` to a private config file. Restart after adding the file or changing the listener. [Template](../discord-part/toolbox.example.json) · [Desktop, account grants and MailServer](https://github.com/LiuLianMagicBox/LiuLianToolBox/blob/main/integrations/liulianbot/README.md)

Mailbox recipients need an account at [LiuLian Mail](https://mail.ttvliulian.com/). In the desktop mailbox settings, enter your `@liulian.dev` address, request a code and save the code from your inbox. Both email and Discord DM delivery require verification, including after upgrading from an administrator-configured email address. Configure SMTP before enabling this feature; the desktop app never needs a mail password.

## Set up a guild

- Use `/setrollerchannel` to choose where members roll maps and operators. `/setrollermode` selects whether results appear in the channel or by DM.
- Use `/setupvoice` to see the current trigger and available voice channels, then choose a channel with `/setprivatevoice`. Joining the trigger opens a temporary voice channel. Its owner can transfer it with `/transfervoice`. The bot removes empty temporary channels.
- Use `/setselfrole` to offer a role to members. Members can list these with `/roles` and select one with `/role`. Run `/setupcheck` to check log targets, voice permissions and role hierarchy.

## Send guild events to a log channel

A guild admin can run `>setlogchannel all #mod-log` after choosing a destination channel. Set a category such as `channelaction` to give it a separate destination. Grant the bot **View Audit Log** to identify the moderator behind role, channel or permission changes, member moderation, server edits and forced voice moves. If Discord publishes the audit entry late, the bot retries for about five seconds, then records an unknown actor if it still cannot find a match.

Edited-message records link to the original message. Deleted-message records show cached attachment names and URLs. Bulk deletions show up to 20 cached previews and the number omitted. Join and leave records include the guild member count after the event. To record bot login and command outcomes in the service log, set `logging_level` to `INFO`. [Bot settings](source-install.md#discord-settings)

## Run an event or map veto

1. Use `/link` with the eight-character code from your website account. Browse the guild’s upcoming events with `/events` and its optional page number.
2. Use the event ID with `/eventjoin`, `/eventleave` or `/eventteams`. When an event fills up, new registrations enter a waitlist. If someone gives up a seat, the first person in the queue gets it automatically. A member with a linked Discord account gets a promotion DM. The website, Android app and bot share the registration status.
3. For map selection, run `/mapveto` with two captains and a playlist. Starting with the first captain, they take turns banning from five maps until one remains. The veto expires after five minutes of inactivity.

If a scheduled announcement is marked `review`, check the destination channel in Discord before confirming delivery or rescheduling in the website or Android admin panel.

## Refresh Rainbow Six Siege data

The bot loads each validated dataset from `shared/r6/runtime/` first. It falls back to the bundled `maplist.json` or `operatorlist.json` in `shared/r6/` if that runtime file is missing or invalid. When migrating an installation that edited the tracked files, copy the versions you want to keep into `shared/r6/runtime/`.

The owner command `>r6update` refreshes both datasets from Ubisoft and applies valid downloads immediately. From a source checkout, run `./build/liulianbot r6 all` and restart the bot to load the result. To refresh just one dataset, replace `all` with `maps` or `operators`.

## Regenerate the command reference

After editing the slash command options, regenerate the reference from the repository root. [Command catalogue](../discord-part/tools/interaction_args.json)

```sh
go run ./discord-part/cmd/liulianbot commands > discord-part/tools/interaction_args.md
```
