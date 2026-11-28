package bot

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/storage"
	dg "github.com/bwmarrin/discordgo"
	"github.com/shirou/gopsutil/v4/process"
)

func help(r *request) error {
	name := r.arg("command")
	if name != "" {
		s, ok := r.cat.byName[name]
		if !ok {
			return r.say(r.t("cmd_not_found", "command", name))
		}
		var usages []string
		for command, options := range s.invocations {
			usage := r.cfgNow.Prefix + command
			if len(s.Subcommands) > 0 {
				usage = "/" + command
			}
			for _, o := range options {
				if o.Required {
					usage += " <" + o.Name + ">"
				} else {
					usage += " [" + o.Name + "]"
				}
			}
			if name == "announce" {
				usage = r.cfgNow.Prefix + "announce [#channel] <content>"
			}
			usages = append(usages, usage)
		}
		e := embed(r.t("help_command_title", "command", name), r.cat.desc(r.lang, name))
		field(e, r.t("help_usage_field"), strings.Join(usages, "\n"))
		return r.embed(e)
	}
	e := embed(r.t("help_menu_title"), r.t("help_menu_desc"))
	for _, group := range []string{"owner", "guild_owner", "guild_admin", "user"} {
		var lines []string
		for _, name := range r.cat.names(group) {
			lines = append(lines, name+" · "+r.cat.desc(r.lang, name))
		}
		fieldLines(e, r.t("help_type_"+group), lines)
	}
	e.Footer = &dg.MessageEmbedFooter{Text: r.t("help_footer", "prefix", r.cfgNow.Prefix)}
	return r.embed(e)
}

func fieldLines(e *dg.MessageEmbed, title string, lines []string) {
	var part string
	for _, line := range lines {
		if len([]rune(part+"\n"+line)) > 1000 {
			field(e, title, part)
			part = ""
		}
		if part != "" {
			part += "\n"
		}
		part += line
	}
	if part != "" {
		field(e, title, part)
	}
}

func language(r *request) error {
	if r.name == "getlang" {
		return r.say(fmt.Sprintf(r.bi("Current language: %s\nAvailable: en, zh_TW", "目前語言：%s\n可選語言：en, zh_TW"), r.lang))
	}
	lang := r.arg("lang")
	if _, ok := r.cat.locales[lang]; !ok {
		return r.say(r.t("language_invalid", "codes", "en, zh_TW"))
	}
	if err := r.db.WithConfigLock(r.ctx, func() error { return r.cfg.SetLanguage(r.gid, lang) }); err != nil {
		return err
	}
	r.lang = lang
	return r.say(r.t("language_set_success", "lang", lang))
}

func admin(r *request) error {
	id := snow(r.arg("user"))
	if id == "" {
		return r.say(r.t("invalid_user"))
	}
	guild := ""
	if strings.Contains(r.name, "guild") {
		guild = r.gid
	}
	add := strings.HasPrefix(r.name, "add")
	var changed bool
	err := r.db.WithConfigLock(r.ctx, func() error { var e error; changed, e = r.cfg.SetAdmin(guild, id, add); return e })
	if err != nil {
		return err
	}
	key := r.name + "_success"
	if !changed {
		switch {
		case guild != "" && add:
			key = "already_guild_admin"
		case guild != "":
			key = "user_not_guild_admin"
		case add:
			key = "already_admin"
		default:
			key = "user_not_admin"
		}
	}
	return r.say(r.t(key, "user", "<@"+id+">"))
}

func permissions(r *request) error {
	lv := level(r.cfgNow, r.server, r.memberInfo, r.user.ID)
	if r.name == "mypermissions" {
		e := embed(r.bi("Your permissions", "你的權限"), lv)
		for _, group := range []string{"owner", "guild_owner", "guild_admin", "user"} {
			if allowed(group, lv) {
				field(e, r.t("help_type_"+group), strings.Join(r.cat.names(group), ", "))
			}
		}
		return r.embed(e)
	}
	var names []string
	for _, id := range r.cfgNow.GuildAdmins[r.gid] {
		names = append(names, "<@"+string(id)+">")
	}
	if len(names) == 0 {
		names = []string{r.t("listguildadmins_no_admins")}
	}
	if r.name == "listguildadmins" {
		return r.pages(append([]string{r.t("listguildadmins_title", "guild", r.server.Name)}, names...))
	}
	e := embed(r.t("permstruct_title", "guild", r.server.Name), r.t("perm_levels_explanation"))
	field(e, r.t("perm_owner_field"), "<@"+r.server.OwnerID+">")
	field(e, r.t("help_type_guild_admin"), strings.Join(names, ", "))
	var discordAdmins []string
	guild, err := r.S.State.Guild(r.gid)
	if err == nil {
		r.S.State.RLock()
		for _, member := range guild.Members {
			if member.User != nil && member.User.ID != r.server.OwnerID && guildPermissions(r.server, member)&dg.PermissionAdministrator != 0 {
				discordAdmins = append(discordAdmins, member.User.Mention())
			}
		}
		r.S.State.RUnlock()
	}
	field(e, r.t("perm_discord_admins_title", "count", strconv.Itoa(len(discordAdmins))), strings.Join(discordAdmins, ", "))
	return r.embed(e)
}

func info(r *request) error {
	r.S.State.RLock()
	user := *r.S.State.User
	guilds := len(r.S.State.Guilds)
	total := 0
	for _, g := range r.S.State.Guilds {
		total += g.MemberCount
	}
	r.S.State.RUnlock()
	e := embed(r.t("getinfo_title", "name", user.Username), "")
	field(e, r.t("field_bot_id"), user.ID)
	field(e, r.t("field_servers"), strconv.Itoa(guilds))
	field(e, r.t("field_total_members"), strconv.Itoa(total))
	field(e, "Go", runtime.Version())
	field(e, "DiscordGo", dg.VERSION)
	field(e, r.t("field_os"), runtime.GOOS+"/"+runtime.GOARCH)
	if proc, err := process.NewProcess(int32(os.Getpid())); err == nil {
		if mem, e2 := proc.MemoryInfoWithContext(r.ctx); e2 == nil {
			field(e, r.t("field_memory"), fmt.Sprintf("%.2f MiB", float64(mem.RSS)/(1<<20)))
		}
		if cpu, e2 := proc.PercentWithContext(r.ctx, time.Second); e2 == nil {
			field(e, r.t("field_cpu"), fmt.Sprintf("%.2f%%", cpu))
		}
	}
	field(e, r.t("field_uptime"), time.Since(r.start).Round(time.Second).String())
	e.Thumbnail = &dg.MessageEmbedThumbnail{URL: user.AvatarURL("")}
	return r.embed(e)
}

func serverList(r *request) error {
	r.S.State.RLock()
	var entries []string
	for _, g := range r.S.State.Guilds {
		entries = append(entries, r.t("server_entry_format", "name", g.Name, "id", g.ID, "members", strconv.Itoa(g.MemberCount), "owner", "<@"+g.OwnerID+">"))
	}
	r.S.State.RUnlock()
	if len(entries) == 0 {
		return r.say(r.t("serverlist_no_servers"))
	}
	slices.Sort(entries)
	for page := range slices.Chunk(entries, 10) {
		if err := r.embed(embed(r.t("serverlist_title", "count", strconv.Itoa(len(entries))), strings.Join(page, "\n\n"))); err != nil {
			return err
		}
	}
	return nil
}

var logTypes = []string{"all", "useraction", "voiceaction", "groupaction", "messageaction", "channelaction", "roleaction"}

func textChannel(ch *dg.Channel) bool {
	return ch != nil && (ch.Type == dg.ChannelTypeGuildText || ch.Type == dg.ChannelTypeGuildNews || ch.IsThread())
}

func (r *request) targetChannel(id string) *dg.Channel {
	if ch := channel(r.server, id); ch != nil {
		return ch
	}
	if id != "" {
		ch, err := r.S.Channel(id, dg.WithContext(r.ctx))
		if err == nil && ch.GuildID == r.gid {
			return ch
		}
	}
	return nil
}

func setLog(r *request) error {
	kind := strings.ToLower(r.arg("log_type"))
	if !slices.Contains(logTypes, kind) {
		return r.say(r.t("setlogchannel_usage", "prefix", r.cfgNow.Prefix))
	}
	ch := r.targetChannel(snow(r.arg("channel")))
	if !textChannel(ch) {
		return r.say(r.t("setlogchannel_not_text"))
	}
	if err := r.db.SetLog(r.ctx, r.gid, kind, ch.ID); err != nil {
		return err
	}
	return r.say(r.t("setlogchannel_success", "channel", ch.Mention()))
}

func unsafeRole(guild string, role *dg.Role) bool {
	return role == nil || role.ID == guild || role.Managed || role.Permissions&(dg.PermissionAdministrator|dg.PermissionManageRoles) != 0
}

func selfRoles(r *request) error {
	if r.name == "setselfrole" || r.name == "removeselfrole" {
		id := snow(r.arg("role"))
		target := role(r.server, id)
		if target == nil {
			return r.say(r.bi("Role not found.", "找不到身份組。"))
		}
		if r.name == "setselfrole" {
			if unsafeRole(r.gid, target) {
				return r.say(r.bi("This role cannot be self-assigned.", "此身份組不可自助領取。"))
			}
			_, err := r.db.ExecContext(r.ctx, "INSERT INTO guild_self_roles(guild_id,role_id,role_name) VALUES(?,?,?) ON DUPLICATE KEY UPDATE role_name=VALUES(role_name)", r.gid, id, target.Name)
			if err != nil {
				return err
			}
		} else {
			if _, err := r.db.ExecContext(r.ctx, "DELETE FROM guild_self_roles WHERE guild_id=? AND role_id=?", r.gid, id); err != nil {
				return err
			}
		}
		return r.say(r.bi("Self-role list updated.", "已更新自助身份組清單。"))
	}
	list, err := r.db.Roles(r.ctx, r.gid)
	if err != nil {
		return err
	}
	if r.name == "roles" {
		lines := []string{r.bi("Available self-roles", "可選身份組")}
		for _, v := range list {
			lines = append(lines, v.ID+" · "+v.Name)
		}
		if len(list) == 0 {
			lines = append(lines, "—")
		}
		return r.pages(lines)
	}
	id := snow(r.arg("role_id"))
	if !slices.ContainsFunc(list, func(v storage.Role) bool { return v.ID == id }) || unsafeRole(r.gid, role(r.server, id)) {
		return r.say(r.bi("This role is unavailable for self-assignment.", "此身份組未開放自助選擇。"))
	}
	member, err := r.member(r.gid, r.user.ID)
	if err != nil {
		return err
	}
	result := r.bi("Added ", "已加入 ")
	if slices.Contains(member.Roles, id) {
		err = r.S.GuildMemberRoleRemove(r.gid, r.user.ID, id, dg.WithContext(r.ctx))
		result = r.bi("Removed ", "已移除 ")
	} else {
		err = r.S.GuildMemberRoleAdd(r.gid, r.user.ID, id, dg.WithContext(r.ctx))
	}
	if status(err) == 403 {
		return r.say(r.bi("The bot cannot manage this role. Check its permissions and role position.", "Bot 無法管理此身份組，請檢查權限及身份組排序。"))
	}
	if err != nil {
		return err
	}
	return r.say(result + "<@&" + id + ">")
}
