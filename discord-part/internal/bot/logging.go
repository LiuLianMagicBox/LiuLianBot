package bot

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/storage"
	dg "github.com/bwmarrin/discordgo"
)

type logState struct {
	mu sync.Mutex
	// A bounded, bot-wide message cache also supplies samples for bulk deletions.
	messages map[string]dg.Message
	ring     [1000]string
	next     int
	known    map[string]bool
	guilds   map[string]*dg.Guild
	roles    map[string]map[string]dg.Role
	members  map[string]map[string]dg.Member
	batchMu  sync.Mutex
	batches  map[string][]*dg.MessageEmbed
}

func (l *logState) init() {
	l.messages = map[string]dg.Message{}
	l.known = map[string]bool{}
	l.guilds = map[string]*dg.Guild{}
	l.roles = map[string]map[string]dg.Role{}
	l.members = map[string]map[string]dg.Member{}
	l.batches = map[string][]*dg.MessageEmbed{}
}

func (l *logState) initialGuilds(gs []*dg.Guild) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.known = map[string]bool{}
	l.guilds = map[string]*dg.Guild{}
	l.roles = map[string]map[string]dg.Role{}
	l.members = map[string]map[string]dg.Member{}
	for _, g := range gs {
		l.known[g.ID] = true
	}
}

func (l *logState) remember(m *dg.Message) {
	if m.GuildID == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, found := l.messages[m.ID]; !found {
		delete(l.messages, l.ring[l.next])
		l.ring[l.next] = m.ID
		l.next = (l.next + 1) % len(l.ring)
	}
	l.messages[m.ID] = *m
}

type logRecord struct {
	guild, kind, title, target, description string
	fields                                  [][2]string
	changes                                 []logChange
	voiceAction                             string
	actions                                 []int
	samples                                 []messageSample
	omitted                                 int
}

type messageSample struct{ author, content string }

func (r *logRecord) add(key string, v any) {
	r.fields = append(r.fields, [2]string{key, fmt.Sprint(v)})
}

func mentionChannel(id string) string {
	if id == "" {
		return "—"
	}
	return "<#" + id + ">"
}

func memberName(u *dg.User) string {
	if u == nil {
		return "—"
	}
	return u.Mention() + " · " + u.Username
}

type logChange struct{ key, old, new string }

func (r *logRecord) change(key string, before, after any) {
	old, newValue := fmt.Sprint(before), fmt.Sprint(after)
	if old != newValue {
		r.changes = append(r.changes, logChange{key, old, newValue})
	}
}

func roleMentions(ids []string) string {
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = "<@&" + id + ">"
	}
	return strings.Join(names, ", ")
}

func (b *Bot) logEvent(ev any) {
	l := &b.logs
	l.mu.Lock()
	defer l.mu.Unlock()
	var r logRecord
	switch e := ev.(type) {
	case *dg.GuildCreate:
		g := e.Guild
		wasKnown := l.known[g.ID]
		l.known[g.ID] = true
		v := *g
		l.guilds[g.ID] = &v
		l.roles[g.ID] = map[string]dg.Role{}
		for _, role := range g.Roles {
			l.roles[g.ID][role.ID] = *role
		}
		l.members[g.ID] = map[string]dg.Member{}
		for _, m := range g.Members {
			if m.User != nil {
				l.members[g.ID][m.User.ID] = *m
			}
		}
		guildID := g.ID
		if g.Unavailable {
			return
		}
		if len(g.Members) < g.MemberCount {
			b.work(func() { report("request guild members", b.S.RequestGuildMembers(guildID, "", 0, "", false)) })
		}
		b.work(func() {
			b.syncGuild(guildID)
			b.cleanupVoice(guildID)
		})
		if wasKnown {
			return
		}
		r = logRecord{guild: g.ID, kind: "groupaction", title: "guild_join_title", target: g.ID, description: g.Name}
		r.add("guild_join_members", g.MemberCount)
		r.add("guild_join_owner", "<@"+g.OwnerID+">")
	case *dg.GuildUpdate:
		g := e.Guild
		old := l.guilds[g.ID]
		v := *g
		l.guilds[g.ID] = &v
		guildID := g.ID
		b.work(func() { b.syncGuild(guildID) })
		if old == nil {
			return
		}
		r = logRecord{guild: g.ID, kind: "groupaction", title: "guild_update_title", target: g.ID, actions: []int{1}}
		r.change("guild_update_name", old.Name, g.Name)
		r.change("guild_update_owner", old.OwnerID, g.OwnerID)
		r.change("guild_update_afk_channel", mentionChannel(old.AfkChannelID), mentionChannel(g.AfkChannelID))
		r.change("guild_update_verification", old.VerificationLevel, g.VerificationLevel)
		r.change("guild_update_notifications", old.DefaultMessageNotifications, g.DefaultMessageNotifications)
		r.change("guild_update_content_filter", old.ExplicitContentFilter, g.ExplicitContentFilter)
		r.change("guild_update_locale", old.PreferredLocale, g.PreferredLocale)
		r.change("guild_update_description", old.Description, g.Description)
		r.change("guild_update_widget", old.WidgetEnabled, g.WidgetEnabled)
		r.change("guild_update_system_channel", old.SystemChannelID, g.SystemChannelID)
		r.change("guild_update_rules_channel", old.RulesChannelID, g.RulesChannelID)
		r.change("guild_update_public_updates_channel", old.PublicUpdatesChannelID, g.PublicUpdatesChannelID)
		if len(r.changes) == 0 {
			return
		}
	case *dg.GuildDelete:
		if e.Unavailable {
			return
		}
		g := l.guilds[e.ID]
		delete(l.known, e.ID)
		delete(l.guilds, e.ID)
		delete(l.roles, e.ID)
		delete(l.members, e.ID)
		r = logRecord{guild: e.ID, kind: "groupaction", title: "guild_leave_title", target: e.ID}
		if g != nil {
			r.description = g.Name
			r.add("guild_leave_members", g.MemberCount)
		}
	case *dg.ChannelCreate:
		r = channelRecord(e.Channel, nil, "create", 10)
	case *dg.ChannelUpdate:
		r = channelRecord(e.Channel, e.BeforeUpdate, "update", 11)
	case *dg.ChannelDelete:
		r = channelRecord(e.Channel, nil, "delete", 12)
	case *dg.GuildRoleCreate, *dg.GuildRoleUpdate, *dg.GuildRoleDelete:
		r = l.roleRecord(e)
	case *dg.GuildMembersChunk:
		if l.members[e.GuildID] == nil {
			l.members[e.GuildID] = map[string]dg.Member{}
		}
		for _, m := range e.Members {
			if m.User != nil {
				l.members[e.GuildID][m.User.ID] = *m
			}
		}
		return
	case *dg.GuildMemberAdd, *dg.GuildMemberRemove, *dg.GuildMemberUpdate:
		r = b.memberRecord(e)
	case *dg.GuildBanAdd:
		r = logRecord{guild: e.GuildID, kind: "useraction", title: "member_ban_title", target: e.User.ID, description: memberName(e.User), actions: []int{22}}
	case *dg.GuildBanRemove:
		r = logRecord{guild: e.GuildID, kind: "useraction", title: "member_unban_title", target: e.User.ID, description: memberName(e.User), actions: []int{23}}
	case *dg.VoiceStateUpdate:
		if e.Member != nil && e.Member.User != nil && e.Member.User.Bot {
			return
		}
		before := ""
		if e.BeforeUpdate != nil {
			before = e.BeforeUpdate.ChannelID
		}
		if before == e.ChannelID {
			return
		}
		r = logRecord{guild: e.GuildID, kind: "voiceaction", title: "voice_event_title", target: e.UserID, description: "<@" + e.UserID + ">"}
		r.add("voice_event_from", mentionChannel(before))
		r.add("voice_event_to", mentionChannel(e.ChannelID))
		switch {
		case before == "":
			r.voiceAction = "voice_event_joined"
		case e.ChannelID == "":
			r.voiceAction = "voice_event_left"
		default:
			r.voiceAction = "voice_event_moved"
			r.actions = []int{26}
		}
	case *dg.MessageUpdate:
		old, ok := l.messages[e.ID]
		if !ok {
			return
		}
		// Partial updates omit unchanged attachments; an empty array clears them.
		if e.Attachments != nil {
			old.Attachments = e.Attachments
			l.messages[e.ID] = old
		}
		if old.Content == e.Content || (e.Content == "" && e.EditedTimestamp == nil) {
			return
		}
		previous := old.Content
		old.Content = e.Content
		l.messages[e.ID] = old
		if old.Author != nil && old.Author.Bot {
			return
		}
		r = logRecord{guild: old.GuildID, kind: "messageaction", title: "message_edited_title", target: e.ID, description: memberName(old.Author)}
		r.add("original_message", previous)
		r.add("modified_message", e.Content)
		r.add("channel", mentionChannel(old.ChannelID))
		r.add("jump_to_message", dg.EndpointDiscord+"channels/"+old.GuildID+"/"+old.ChannelID+"/"+old.ID)
	case *dg.MessageDelete:
		m, ok := l.messages[e.ID]
		if !ok {
			return
		}
		delete(l.messages, e.ID)
		if m.Author != nil && m.Author.Bot {
			return
		}
		r = logRecord{guild: m.GuildID, kind: "messageaction", title: "message_deleted_title", target: m.ID, description: memberName(m.Author)}
		r.add("original_message", m.Content)
		r.add("channel", mentionChannel(m.ChannelID))
		var links []string
		for _, a := range m.Attachments {
			links = append(links, a.Filename+" ("+a.URL+")")
		}
		if len(links) > 0 {
			r.add("attachments", strings.Join(links, "\n"))
		}
	case *dg.MessageDeleteBulk:
		r = logRecord{guild: e.GuildID, kind: "messageaction", title: "bulk_delete_title", target: e.ChannelID}
		for _, id := range e.Messages {
			if m, ok := l.messages[id]; ok {
				if len(r.samples) < 20 {
					r.samples = append(r.samples, messageSample{author: memberName(m.Author), content: clip(m.Content, 200)})
				}
				delete(l.messages, id)
			}
		}
		r.omitted = len(e.Messages) - len(r.samples)
		r.add("bulk_delete_count", len(e.Messages))
		r.add("channel", mentionChannel(e.ChannelID))
	default:
		return
	}
	if r.kind == "channelaction" {
		id := r.guild
		b.work(func() { b.syncGuild(id) })
	}
	if r.guild != "" && r.title != "" {
		b.work(func() { b.queueLog(r) })
	}
}

func channelRecord(ch, old *dg.Channel, op string, action int) logRecord {
	r := logRecord{guild: ch.GuildID, kind: "channelaction", title: "channel_" + op + "_title", target: ch.ID, description: ch.Name, actions: []int{action}}
	if op != "update" {
		r.add("channel_create_type", ch.Type)
		r.add("channel_create_category", mentionChannel(ch.ParentID))
		if ch.Topic != "" {
			r.add("channel_create_topic", ch.Topic)
		}
		return r
	}
	if old != nil {
		r.change("channel_update_name", old.Name, ch.Name)
		r.change("channel_update_topic_changed", old.Topic, ch.Topic)
		r.change("channel_update_slowmode", old.RateLimitPerUser, ch.RateLimitPerUser)
		r.change("channel_update_nsfw", old.NSFW, ch.NSFW)
		r.change("channel_update_user_limit", old.UserLimit, ch.UserLimit)
		r.change("channel_update_bitrate", old.Bitrate/1000, ch.Bitrate/1000)
		r.change("channel_update_category", mentionChannel(old.ParentID), mentionChannel(ch.ParentID))
		if !reflect.DeepEqual(old.PermissionOverwrites, ch.PermissionOverwrites) {
			r.changes = append(r.changes, logChange{key: "channel_update_permissions"})
			r.actions = []int{11, 13, 14, 15}
		}
		if len(r.changes) == 0 {
			r.title = ""
		}
	}
	return r
}

func (l *logState) roleRecord(ev any) logRecord {
	var g, op, id string
	var role *dg.Role
	var action int
	switch e := ev.(type) {
	case *dg.GuildRoleCreate:
		g, op, role, action = e.GuildID, "create", e.Role, 30
	case *dg.GuildRoleUpdate:
		g, op, role, action = e.GuildID, "update", e.Role, 31
	case *dg.GuildRoleDelete:
		g, op, id, action = e.GuildID, "delete", e.RoleID, 32
	}
	if l.roles[g] == nil {
		l.roles[g] = map[string]dg.Role{}
	}
	if role != nil {
		id = role.ID
	}
	old, known := l.roles[g][id]
	r := logRecord{guild: g, kind: "roleaction", title: "role_" + op + "_title", target: id, actions: []int{action}}
	if role == nil {
		delete(l.roles[g], id)
		role = &old
	} else {
		l.roles[g][id] = *role
	}
	r.description = role.Name
	if op == "update" && known {
		r.change("role_update_name", old.Name, role.Name)
		r.change("role_update_color", fmt.Sprintf("#%06x", old.Color), fmt.Sprintf("#%06x", role.Color))
		r.change("role_update_hoist", old.Hoist, role.Hoist)
		r.change("role_update_mentionable", old.Mentionable, role.Mentionable)
		r.change("role_update_permissions", old.Permissions, role.Permissions)
		if len(r.changes) == 0 {
			r.title = ""
		}
	} else {
		r.add("role_create_color", fmt.Sprintf("#%06x", role.Color))
		r.add("role_create_hoist", role.Hoist)
		r.add("role_create_mentionable", role.Mentionable)
	}
	return r
}

func (b *Bot) memberRecord(ev any) logRecord {
	l := &b.logs
	var m, old *dg.Member
	var op string
	var actions []int
	switch e := ev.(type) {
	case *dg.GuildMemberAdd:
		m, op = e.Member, "join"
	case *dg.GuildMemberRemove:
		m, op, actions = e.Member, "leave", []int{20, 21}
	case *dg.GuildMemberUpdate:
		m, old, op, actions = e.Member, e.BeforeUpdate, "update", []int{24, 25}
	}
	if m.User == nil {
		return logRecord{}
	}
	g, id := m.GuildID, m.User.ID
	if l.members[g] == nil {
		l.members[g] = map[string]dg.Member{}
	}
	cached, ok := l.members[g][id]
	if old == nil && ok {
		old = &cached
	}
	if op == "leave" {
		delete(l.members[g], id)
	} else {
		l.members[g][id] = *m
	}
	r := logRecord{guild: g, kind: "useraction", title: "member_" + op + "_title", target: id, description: memberName(m.User), actions: actions}
	if op == "update" {
		if old == nil {
			return logRecord{}
		}
		r.change("member_update_nickname", old.Nick, m.Nick)
		for _, change := range []struct {
			key      string
			from, to []string
		}{
			{"member_update_roles_added", m.Roles, old.Roles},
			{"member_update_roles_removed", old.Roles, m.Roles},
		} {
			var roles []string
			for _, id := range change.from {
				if !slices.Contains(change.to, id) {
					roles = append(roles, id)
				}
			}
			if len(roles) > 0 {
				r.changes = append(r.changes, logChange{key: change.key, new: roleMentions(roles)})
			}
		}
		if len(r.changes) == 0 {
			return logRecord{}
		}
		return r
	}
	// DiscordGo applies member count changes before this synchronous gateway handler.
	if guild, err := b.S.State.Guild(g); err == nil && !guild.Unavailable {
		r.add("member_"+op+"_count", guild.MemberCount)
	}
	if op == "join" {
		if t, err := dg.SnowflakeTimestamp(id); err == nil {
			r.add("member_join_created", t.UTC().Format(time.DateOnly))
		}
	} else if old != nil {
		r.add("member_leave_roles", roleMentions(old.Roles))
		if !old.JoinedAt.IsZero() {
			r.add("member_leave_joined_for", time.Since(old.JoinedAt).Round(time.Hour))
		}
	}
	return r
}

func (b *Bot) syncGuild(id string) {
	b.syncMu.Lock()
	defer b.syncMu.Unlock()
	g := b.guild(id)
	if g == nil || g.Unavailable || g.Name == "" {
		return
	}
	var channels []storage.Channel
	for _, ch := range g.Channels {
		kind := ""
		switch ch.Type {
		case dg.ChannelTypeGuildNews, dg.ChannelTypeGuildText:
			kind = "text"
		case dg.ChannelTypeGuildVoice:
			kind = "voice"
		}
		if kind != "" {
			channels = append(channels, storage.Channel{ID: ch.ID, Name: ch.Name, Type: kind})
		}
	}
	report("sync guild metadata", b.db.SyncGuild(b.ctx, id, g.Name, g.OwnerID, channels))
}

func (b *Bot) actor(ctx context.Context, guild, target string, actions []int) string {
	filters := slices.Clone(actions)
	if slices.Contains(actions, 26) {
		filters = append(filters, 0)
	}
	for attempt := 0; attempt < 6; attempt++ {
		for _, filter := range filters {
			limit := 50
			if filter == 0 {
				limit = 100
			}
			a, err := b.S.GuildAuditLog(guild, "", "", filter, limit, dg.WithContext(ctx))
			if err != nil {
				if status(err) != 403 {
					report("audit log "+guild, safeDiscordError(err))
				}
				return ""
			}
			for _, entry := range a.AuditLogEntries {
				when, err := dg.SnowflakeTimestamp(entry.ID)
				if err != nil || time.Since(when) > 30*time.Second {
					continue
				}
				if entry.ActionType == nil || !slices.Contains(actions, int(*entry.ActionType)) {
					continue
				}
				if entry.TargetID == target || (entry.Options != nil && entry.Options.ID == target) {
					return entry.UserID
				}
			}
		}
		if attempt < 5 {
			select {
			case <-ctx.Done():
				return ""
			case <-time.After(time.Second):
			}
		}
	}
	return ""
}

func (b *Bot) queueLog(r logRecord) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(b.ctx), 8*time.Second)
	defer cancel()
	logs, err := b.db.Logs(ctx, r.guild)
	if err != nil {
		report("read log channels", err)
		return
	}
	ch := logs[r.kind]
	if ch == "" {
		ch = logs["all"]
	}
	if ch == "" {
		return
	}
	cfg, err := b.cfg.Current()
	if err != nil {
		report("log language", err)
		return
	}
	lang := cfg.Language(r.guild)
	e := embed(b.cat.t(lang, r.title), r.description)
	e.Timestamp = time.Now().UTC().Format(time.RFC3339)
	e.Footer = &dg.MessageEmbedFooter{Text: "ID: " + r.target}
	if r.voiceAction != "" {
		field(e, b.cat.t(lang, "voice_event_action"), b.cat.t(lang, r.voiceAction))
	}
	if len(r.changes) > 0 {
		var lines []string
		for _, change := range r.changes {
			lines = append(lines, b.cat.t(lang, change.key, "old", change.old, "new", change.new, "roles", change.new))
		}
		label := strings.TrimSuffix(r.title, "_title") + "_changes"
		fieldLines(e, b.cat.t(lang, label), lines)
	}
	for _, f := range r.fields {
		value := f[1]
		if value == "" && (f[0] == "original_message" || f[0] == "modified_message") {
			value = b.cat.t(lang, "no_text_content")
		}
		field(e, b.cat.t(lang, f[0]), value)
	}
	if len(r.samples) > 0 || r.omitted > 0 {
		var lines []string
		for _, sample := range r.samples {
			content := sample.content
			if content == "" {
				content = b.cat.t(lang, "no_text_content")
			}
			lines = append(lines, sample.author+" · "+content)
		}
		if r.omitted > 0 {
			lines = append(lines, b.cat.t(lang, "bulk_delete_more", "count", fmt.Sprint(r.omitted)))
		}
		fieldLines(e, b.cat.t(lang, "bulk_delete_messages"), lines)
	}
	if len(r.actions) > 0 {
		actor := b.actor(ctx, r.guild, r.target, r.actions)
		label := b.cat.t(lang, "audit_actor_unknown")
		if actor != "" {
			label = "<@" + actor + "> · " + actor
		}
		field(e, b.cat.t(lang, "audit_actor"), label)
	}
	b.logs.batchMu.Lock()
	b.logs.batches[ch] = append(b.logs.batches[ch], e)
	b.logs.batchMu.Unlock()
}

func embedSize(e *dg.MessageEmbed) int {
	n := len([]rune(e.Title + e.Description))
	if e.Footer != nil {
		n += len([]rune(e.Footer.Text))
	}
	for _, f := range e.Fields {
		n += len([]rune(f.Name + f.Value))
	}
	return n
}

func (b *Bot) flush(ctx context.Context) {
	b.logs.batchMu.Lock()
	pending := b.logs.batches
	b.logs.batches = map[string][]*dg.MessageEmbed{}
	b.logs.batchMu.Unlock()
	for ch, items := range pending {
		for len(items) > 0 {
			n, size := 1, embedSize(items[0])
			for n < len(items) && n < 10 && size+embedSize(items[n]) <= 6000 {
				size += embedSize(items[n])
				n++
			}
			_, err := b.S.ChannelMessageSendComplex(ch, &dg.MessageSend{Embeds: items[:n], AllowedMentions: &dg.MessageAllowedMentions{Parse: []dg.AllowedMentionType{}}}, dg.WithContext(ctx))
			if err != nil {
				report("send log batch", safeDiscordError(err))
			}
			items = items[n:]
		}
	}
}
