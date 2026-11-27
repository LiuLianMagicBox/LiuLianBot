package bot

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/storage"
	dg "github.com/bwmarrin/discordgo"
)

const voiceBasic = dg.PermissionVoiceConnect | dg.PermissionVoiceSpeak
const voiceManage = dg.PermissionManageChannels | dg.PermissionVoiceMoveMembers | dg.PermissionVoiceMuteMembers | dg.PermissionVoiceDeafenMembers

func voiceOf(g *dg.Guild, user string) string {
	if g != nil {
		for _, v := range g.VoiceStates {
			if v.UserID == user {
				return v.ChannelID
			}
		}
	}
	return ""
}

func occupied(g *dg.Guild, ch string) bool {
	return slices.ContainsFunc(g.VoiceStates, func(v *dg.VoiceState) bool { return v.ChannelID == ch })
}

func (b *Bot) voiceChange(guild, user, before, after string) {
	if after != "" {
		b.voiceMu.Lock()
		err := b.enterVoice(guild, user, after)
		b.voiceMu.Unlock()
		report("private voice entry", err)
	}
	if before != "" {
		select {
		case <-b.ctx.Done():
			return
		case <-time.After(time.Second):
		}
		b.voiceMu.Lock()
		defer b.voiceMu.Unlock()
		var id string
		err := b.db.QueryRowContext(b.ctx, "SELECT channel_id FROM private_voice_channels WHERE guild_id=? AND channel_id=? AND config_type='private'", guild, before).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return
		}
		if err == nil {
			err = b.removeEmpty(guild, id)
		}
		report("private voice exit", err)
	}
}

func (b *Bot) enterVoice(guild, user, after string) error {
	trigger, err := b.db.Trigger(b.ctx, guild)
	if err != nil || trigger != after {
		return err
	}
	g := b.guild(guild)
	if g == nil || g.Unavailable || voiceOf(g, user) != after {
		return nil
	}
	ch := channel(g, trigger)
	if ch == nil || ch.Type != dg.ChannelTypeGuildVoice {
		return nil
	}
	opt := dg.WithContext(b.ctx)
	existing, err := b.db.OwnedChannel(b.ctx, guild, user)
	if err != nil {
		return err
	}
	if existing != "" {
		if err = b.S.GuildMemberMove(guild, user, &existing, opt); err == nil {
			return nil
		}
		if status(err) != 404 {
			return err
		}
		if _, err = b.S.Channel(existing, opt); err == nil || status(err) != 404 {
			return err
		}
		if _, err = b.db.ExecContext(b.ctx, "DELETE FROM private_voice_channels WHERE channel_id=? AND config_type='private'", existing); err != nil {
			return err
		}
	}
	member, err := b.member(guild, user)
	if err != nil {
		return err
	}
	name := member.Nick
	if name == "" {
		name = member.User.GlobalName
	}
	if name == "" {
		name = member.User.Username
	}
	perms := []*dg.PermissionOverwrite{{ID: guild, Type: dg.PermissionOverwriteTypeRole, Allow: voiceBasic}, {ID: user, Type: dg.PermissionOverwriteTypeMember, Allow: voiceBasic | voiceManage}}
	if category := channel(g, ch.ParentID); category != nil {
		for _, v := range category.PermissionOverwrites {
			if v.ID != guild && v.ID != user {
				perms = append(perms, v)
			}
		}
	}
	created, err := b.S.GuildChannelCreateComplex(guild, dg.GuildChannelCreateData{Name: clip(name+"'s Channel", 100), Type: dg.ChannelTypeGuildVoice, ParentID: ch.ParentID, PermissionOverwrites: perms}, opt)
	if err != nil {
		return err
	}
	// Persist before moving so a restart can recover all created channels.
	if err = b.db.AddVoice(b.ctx, storage.Voice{Guild: guild, ID: created.ID, Owner: user}, created.Name); err != nil {
		_, undo := b.S.ChannelDelete(created.ID, opt)
		report("undo private channel creation", undo)
		return err
	}
	if err = b.S.GuildMemberMove(guild, user, &created.ID, opt); err != nil {
		report("undo failed voice move", b.removeEmpty(guild, created.ID))
		return err
	}
	return nil
}

func (b *Bot) removeEmpty(guild, id string) error {
	g := b.guild(guild)
	if g == nil || g.Unavailable || occupied(g, id) {
		return nil
	}
	ch := channel(g, id)
	opt := dg.WithContext(b.ctx)
	if ch == nil {
		remote, err := b.S.Channel(id, opt)
		if err == nil && remote != nil {
			return nil
		} // Gateway has not caught up yet.
		if status(err) != 404 {
			return err
		}
	} else {
		if ch.Type != dg.ChannelTypeGuildVoice {
			return nil
		}
		if _, err := b.S.ChannelDelete(id, opt); err != nil && status(err) != 404 {
			return err
		}
	}
	_, err := b.db.ExecContext(b.ctx, "DELETE FROM private_voice_channels WHERE guild_id=? AND channel_id=? AND config_type='private'", guild, id)
	return err
}

func (b *Bot) cleanupVoice(guild string) {
	b.voiceMu.Lock()
	defer b.voiceMu.Unlock()
	all, err := b.db.PrivateChannels(b.ctx, guild)
	if err != nil {
		report("load private channels", err)
		return
	}
	for _, v := range all {
		report("clean private channel", b.removeEmpty(v.Guild, v.ID))
	}
}

func voiceSettings(r *request) error {
	chID, err := r.db.Trigger(r.ctx, r.gid)
	if err != nil {
		return err
	}
	if r.name == "removeprivatevoice" {
		if chID == "" {
			return r.say(r.t("pv_no_trigger_info"))
		}
		if err = r.db.SetTrigger(r.ctx, r.gid, "", r.user.ID); err != nil {
			return err
		}
		return r.say(r.t("pv_removed_success"))
	}
	current := r.t("pv_no_trigger")
	if chID != "" {
		current = r.t("pv_current_trigger", "channel", "<#"+chID+">")
	}
	if r.name == "setupvoice" {
		e := embed(r.t("setupvoice_title"), r.t("setupvoice_steps"))
		field(e, r.bi("Current setting", "目前設定"), current)
		var channels []string
		for _, ch := range r.server.Channels {
			if ch.Type == dg.ChannelTypeGuildVoice {
				channels = append(channels, ch.Mention()+" · "+ch.ID)
			}
		}
		if len(channels) == 0 {
			field(e, r.t("setupvoice_options_title"), r.t("setupvoice_no_voice_channels"))
		} else {
			field(e, r.t("setupvoice_options_title"), strings.Join(channels[:min(len(channels), 20)], "\n"))
			field(e, r.bi("Usage", "用法"), r.cfgNow.Prefix+"setprivatevoice <channel_id>")
		}
		return r.embed(e)
	}
	raw := r.arg("channel")
	if raw == "" {
		return r.embed(embed(r.t("pv_title"), current+"\n"+r.cfgNow.Prefix+"setprivatevoice <channel_id>"))
	}
	if snow(raw) == "" {
		return r.say(r.t("pv_invalid_channel_id"))
	}
	ch := r.targetChannel(snow(raw))
	if ch == nil {
		return r.say(r.t("pv_channel_not_found"))
	}
	if ch.Type != dg.ChannelTypeGuildVoice {
		return r.say(r.t("pv_not_voice_channel"))
	}
	if err = r.db.SetTrigger(r.ctx, r.gid, ch.ID, r.user.ID); err != nil {
		return err
	}
	return r.embed(embed(r.t("pv_configured_title"), r.t("pv_configured_desc", "channel_name", ch.Name)))
}

func transferVoice(r *request) error {
	r.voiceMu.Lock()
	defer r.voiceMu.Unlock()
	to := snow(r.arg("user"))
	if to == "" {
		return r.say(r.t("transfervoice_usage", "prefix", r.cfgNow.Prefix))
	}
	if to == r.user.ID {
		return r.say(r.t("transfervoice_self"))
	}
	g := r.guild(r.gid)
	id, err := r.db.OwnedChannel(r.ctx, r.gid, r.user.ID)
	if err != nil {
		return err
	}
	ch := channel(g, id)
	if id == "" || ch == nil {
		return r.say(r.t("transfervoice_no_channel"))
	}
	if voiceOf(g, to) != id {
		return r.say(r.t("transfervoice_target_not_in_channel", "user", "<@"+to+">", "channel", ch.Name))
	}
	var previous, target *dg.PermissionOverwrite
	for _, p := range ch.PermissionOverwrites {
		if p.ID == r.user.ID {
			previous = p
		}
		if p.ID == to {
			target = p
		}
	}
	opt := dg.WithContext(r.ctx)
	restore := func(user string, p *dg.PermissionOverwrite) {
		var err error
		if p == nil {
			err = r.S.ChannelPermissionDelete(id, user, opt)
		} else {
			err = r.S.ChannelPermissionSet(id, user, p.Type, p.Allow, p.Deny, opt)
		}
		if status(err) != 404 {
			report("restore voice permissions", err)
		}
	}
	if err = r.S.ChannelPermissionSet(id, r.user.ID, dg.PermissionOverwriteTypeMember, voiceBasic, voiceManage, opt); err != nil {
		return err
	}
	if err = r.S.ChannelPermissionSet(id, to, dg.PermissionOverwriteTypeMember, voiceBasic|voiceManage, 0, opt); err == nil {
		var res sql.Result
		res, err = r.db.ExecContext(r.ctx, "UPDATE private_voice_channels SET owner_id=? WHERE channel_id=? AND owner_id=? AND config_type='private'", to, id, r.user.ID)
		if err == nil {
			n, e := res.RowsAffected()
			err = e
			if n != 1 {
				err = errors.New("private voice ownership changed")
			}
		}
	}
	if err != nil {
		restore(to, target)
		restore(r.user.ID, previous)
		return err
	}
	return r.say(r.t("transfervoice_success", "channel", ch.Mention(), "user", "<@"+to+">"))
}

func setupCheck(r *request) error {
	logs, err := r.db.Logs(r.ctx, r.gid)
	if err != nil {
		return err
	}
	trigger, err := r.db.Trigger(r.ctx, r.gid)
	if err != nil {
		return err
	}
	roles, err := r.db.Roles(r.ctx, r.gid)
	if err != nil {
		return err
	}
	me, err := r.member(r.gid, r.self())
	if err != nil {
		return err
	}
	guildPerm := guildPermissions(r.server, me)
	var issues []string
	check := func(label string, perms int64, required map[string]int64) {
		var missing []string
		for name, bit := range required {
			if perms&bit == 0 {
				missing = append(missing, name)
			}
		}
		if len(missing) > 0 {
			slices.Sort(missing)
			issues = append(issues, label+" · "+strings.Join(missing, ", "))
		}
	}
	check("Audit Log", guildPerm, map[string]int64{"view_audit_log": dg.PermissionViewAuditLogs})
	if logs["all"] == "" {
		for _, k := range logTypes[1:] {
			if logs[k] == "" {
				issues = append(issues, "/setlogchannel "+k)
			}
		}
	}
	for k, id := range logs {
		ch := r.targetChannel(id)
		if !textChannel(ch) {
			issues = append(issues, k+" · /setlogchannel")
			continue
		}
		perm, _ := r.S.State.UserChannelPermissions(me.User.ID, id)
		check(ch.Mention(), perm, map[string]int64{"view_channel": dg.PermissionViewChannel, "send_messages": dg.PermissionSendMessages, "embed_links": dg.PermissionEmbedLinks})
	}
	voice := channel(r.server, trigger)
	if voice == nil || voice.Type != dg.ChannelTypeGuildVoice {
		issues = append(issues, "/setprivatevoice")
	} else {
		need := map[string]int64{"view_channel": dg.PermissionViewChannel, "connect": dg.PermissionVoiceConnect, "move_members": dg.PermissionVoiceMoveMembers}
		perm, _ := r.S.State.UserChannelPermissions(me.User.ID, trigger)
		check(voice.Mention(), perm, need)
		perm = guildPerm
		if voice.ParentID != "" {
			perm, _ = r.S.State.UserChannelPermissions(me.User.ID, voice.ParentID)
		}
		need["manage_channels"] = dg.PermissionManageChannels
		need["manage_roles"] = dg.PermissionManageRoles
		check(r.bi("Voice channel creation", "建立語音頻道"), perm, need)
	}
	if len(roles) > 0 {
		check(r.bi("Self-roles", "自助身份組"), guildPerm, map[string]int64{"manage_roles": dg.PermissionManageRoles})
	}
	top := -1
	for _, v := range r.server.Roles {
		if slices.Contains(me.Roles, v.ID) && v.Position > top {
			top = v.Position
		}
	}
	for _, v := range roles {
		target := role(r.server, v.ID)
		if unsafeRole(r.gid, target) || target.Position >= top {
			issues = append(issues, fmt.Sprintf("%s (%s) · %s", v.Name, v.ID, r.bi("check role permissions and hierarchy", "檢查身份組權限及排序")))
		}
	}
	if len(issues) == 0 {
		return r.say(r.bi("✅ Log, voice and self-role checks passed.", "✅ 記錄、語音及自助身份組通過檢查。"))
	}
	slices.Sort(issues)
	return r.pages(append([]string{r.bi("Server setup check", "伺服器設定檢查")}, issues...))
}
