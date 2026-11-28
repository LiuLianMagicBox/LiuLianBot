# Slash interaction arguments

Generated from the command catalogue with `liulianbot commands`.

## guild_admin

| Command | Options |
| --- | --- |
| `/announce` | `content` (str, required)<br>`channel` (text_channel, optional) |
| `/removeprivatevoice` |  |
| `/removeselfrole` | `role` (role, required) |
| `/setlang` | `lang` (str, required) · en, zh_TW |
| `/setlogchannel` | `log_type` (str, required) · all, useraction, voiceaction, groupaction, messageaction, channelaction, roleaction<br>`channel` (text_channel, required) |
| `/setprivatevoice` | `channel` (voice_channel, optional) |
| `/setrollerchannel` | `channel` (text_channel, required)<br>`mode` (str, optional) · dm, channel |
| `/setrollermode` | `mode` (str, required) · dm, channel |
| `/setselfrole` | `role` (role, required) |
| `/setupcheck` |  |
| `/setupvoice` |  |

## guild_owner

| Command | Options |
| --- | --- |
| `/addguildadmin` | `user` (user, required) |
| `/guildpermissions` |  |
| `/removeguildadmin` | `user` (user, required) |

## owner

| Command | Options |
| --- | --- |
| `/addadmin` | `user` (user, required) |
| `/getinfo` |  |
| `/getserverlist` |  |
| `/r6update` |  |
| `/removeadmin` | `user` (user, required) |
| `/update` |  |

## user

| Command | Options |
| --- | --- |
| `/eventjoin` | `event_id` (int, required) |
| `/eventleave` | `event_id` (int, required) |
| `/events` | `page` (int, optional) |
| `/eventteams` | `event_id` (int, required) |
| `/getlang` |  |
| `/getr6mapinfo` | `map_name` (str, required) |
| `/help` | `command` (str, optional) |
| `/link` | `code` (str, required) |
| `/listguildadmins` |  |
| `/mapveto` | `captain_a` (user, required)<br>`captain_b` (user, required)<br>`playlist` (str, required) · Ranked, Unranked, Quick Match, Team Deathmatch |
| `/mypermissions` |  |
| `/r6maproll` |  |
| `/r6opsroll` | `side` (str, optional) · att, def |
| `/role` | `role_id` (str, required) |
| `/roles` |  |
| `/roller` | `target` (str, optional) · att, def, map |
| `/toolbox link` |  |
| `/toolbox unlink` | `pc` (str, required) |
| `/toolbox alarm` | `time` (str, required)<br>`pc` (str, optional) |
| `/toolbox contact` | `user` (user, required) |
| `/toolbox message` | `user` (user, required)<br>`text` (str, required) |
| `/toolbox receipt` | `id` (str, required) |
| `/transfervoice` | `user` (user, required) |
