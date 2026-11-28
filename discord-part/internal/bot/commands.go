package bot

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/config"
	dg "github.com/bwmarrin/discordgo"
)

type request struct {
	*Bot
	cfgNow               config.Config
	name, gid, cid, lang string
	user                 *dg.User
	memberInfo           *dg.Member
	server               *dg.Guild
	args                 map[string]string
	interaction          *dg.Interaction
	responded            bool
	progressID           string
}

type command func(*request) error

var handlers = map[string]command{
	"toolbox": toolboxCommand,
	"help":    help, "getlang": language, "setlang": language, "listguildadmins": permissions, "guildpermissions": permissions, "mypermissions": permissions,
	"addadmin": admin, "removeadmin": admin, "addguildadmin": admin, "removeguildadmin": admin, "getinfo": info, "getserverlist": serverList,
	"link": linkAccount, "events": events, "eventjoin": events, "eventleave": events, "eventteams": events, "announce": announce,
	"role": selfRoles, "roles": selfRoles, "setselfrole": selfRoles, "removeselfrole": selfRoles, "setupcheck": setupCheck, "setlogchannel": setLog,
	"r6maproll": r6Command, "r6opsroll": r6Command, "getr6mapinfo": r6Command, "roller": roller, "mapveto": veto, "r6update": refreshR6,
	"setrollerchannel": rollerSettings, "setrollermode": rollerSettings, "setprivatevoice": voiceSettings, "removeprivatevoice": voiceSettings, "setupvoice": voiceSettings, "transfervoice": transferVoice, "update": updateCommand,
}

func split(s string) (string, string) {
	s = strings.TrimSpace(s)
	i := strings.IndexFunc(s, unicode.IsSpace)
	if i < 0 {
		return s, ""
	}
	return s[:i], strings.TrimSpace(s[i:])
}

func prefixArgs(s spec, raw string) map[string]string {
	args := map[string]string{}
	if s.Name == "announce" {
		first, rest := split(raw)
		if strings.HasPrefix(first, "<#") {
			args["channel"] = first
			args["content"] = rest
		} else {
			args["content"] = raw
		}
		return args
	}
	if s.Name == "setlogchannel" {
		first, rest := split(raw)
		if rest == "" {
			args["channel"] = first
			args["log_type"] = "all"
			return args
		}
	}
	for i, o := range s.Options {
		if i == len(s.Options)-1 {
			args[o.Name] = raw
			break
		}
		args[o.Name], raw = split(raw)
	}
	return args
}

var numericID = regexp.MustCompile(`^[0-9]{1,20}$`)

func snow(s string) string {
	for _, prefix := range []string{"<@!", "<@&", "<@", "<#"} {
		if strings.HasPrefix(s, prefix) && strings.HasSuffix(s, ">") {
			s = s[len(prefix) : len(s)-1]
			break
		}
	}
	if !numericID.MatchString(s) {
		return ""
	}
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil || n == 0 {
		return ""
	}
	return strconv.FormatUint(n, 10)
}

func (b *Bot) prefix(m *dg.Message) {
	cfg, err := b.cfg.Current()
	if err != nil {
		report("read configuration", err)
		return
	}
	if !strings.HasPrefix(m.Content, cfg.Prefix) {
		return
	}
	name, raw := split(strings.TrimPrefix(m.Content, cfg.Prefix))
	if name == "" {
		return
	}
	r := &request{Bot: b, cfgNow: cfg, name: name, gid: m.GuildID, cid: m.ChannelID, user: m.Author, memberInfo: m.Member, args: prefixArgs(b.cat.byName[name], raw)}
	if len(m.Mentions) > 0 && slices.Contains([]string{"addadmin", "removeadmin", "addguildadmin", "removeguildadmin"}, name) {
		r.args["user"] = m.Mentions[0].ID
	}
	b.execute(r)
}

func (b *Bot) interaction(i *dg.Interaction) {
	if i.Type == dg.InteractionMessageComponent {
		b.component(i)
		return
	}
	if i.Type != dg.InteractionApplicationCommand {
		return
	}
	user := i.User
	if i.Member != nil {
		user = i.Member.User
	}
	if user == nil {
		return
	}
	data := i.ApplicationCommandData()
	ack := &dg.InteractionResponse{Type: dg.InteractionResponseDeferredChannelMessageWithSource}
	if b.cat.byName[data.Name].Ephemeral {
		ack.Data = &dg.InteractionResponseData{Flags: dg.MessageFlagsEphemeral}
	}
	if err := b.S.InteractionRespond(i, ack, dg.WithContext(b.ctx)); err != nil {
		report("acknowledge interaction", err)
		return
	}
	cfg, err := b.cfg.Current()
	if err != nil {
		report("read configuration", err)
		text := "Bot configuration unavailable."
		_, _ = b.S.InteractionResponseEdit(i, &dg.WebhookEdit{Content: &text})
		return
	}
	args := map[string]string{}
	for _, o := range data.Options {
		switch v := o.Value.(type) {
		case string:
			args[o.Name] = v
		case float64:
			args[o.Name] = strconv.FormatFloat(v, 'f', -1, 64)
		default:
			args[o.Name] = fmt.Sprint(v)
		}
	}
	b.execute(&request{Bot: b, cfgNow: cfg, name: data.Name, gid: i.GuildID, cid: i.ChannelID, user: user, memberInfo: i.Member, args: args, interaction: i})
}

func (b *Bot) execute(r *request) {
	r.lang = r.cfgNow.Language(r.gid)
	r.server = b.guild(r.gid)
	if r.gid != "" {
		b.work(func() { report("command statistic", b.db.Count(b.ctx, r.gid, false)) })
	}
	if r.memberInfo != nil {
		m := *r.memberInfo
		m.User = r.user
		r.memberInfo = &m
	}
	guild := "DM"
	if r.gid != "" {
		guild = r.gid
	}
	log := slog.With("command", r.name, "user", r.user.Username, "user_id", r.user.ID, "guild", guild)
	if r.server != nil {
		log = log.With("guild_name", r.server.Name)
	}
	s, ok := b.cat.byName[r.name]
	if !ok {
		log.Warn("unknown command")
		report("unknown command response", r.say(r.t("cmd_not_found", "command", r.name)))
		return
	}
	log = log.With("required_group", s.Group)
	log.Info("command requested")
	if r.gid != "" && r.server == nil {
		log.Warn("command guild unavailable")
		report("guild unavailable response", r.say(r.bi("Server information is temporarily unavailable.", "伺服器資料暫時未能讀取。")))
		return
	}
	if !allowed(s.Group, level(r.cfgNow, r.server, r.memberInfo, r.user.ID)) {
		log.Warn("command permission denied")
		key := map[string]string{"owner": "owner_only", "guild_owner": "guild_owner_only", "guild_admin": "require_guild_admin"}[s.Group]
		report("permission response", r.say(r.t("permission_denied", "error", r.t(key))))
		return
	}
	if r.gid == "" && (s.Group == "guild_admin" || s.Group == "guild_owner" || guildUserCommands[r.name]) {
		log.Warn("guild-only command requested in DM")
		report("guild-only response", r.say(r.t("must_be_in_guild")))
		return
	}
	log.Info("executing command")
	if err := handlers[r.name](r); err != nil {
		ref := randomID()
		log.Error("command failed", "reference", ref, "error", safeDiscordError(err))
		report("error response", r.say(strings.TrimRight(r.t("error_executing_command", "error", ""), " :：")+" ("+ref+")"))
		return
	}
	log.Info("command completed")
}

var guildUserCommands = map[string]bool{
	"events": true, "eventjoin": true, "eventleave": true, "eventteams": true,
	"getlang": true, "listguildadmins": true, "mapveto": true, "role": true,
	"roles": true, "transfervoice": true,
}

func safeDiscordError(err error) error {
	var re *dg.RESTError
	if errors.As(err, &re) && re.Response != nil {
		return fmt.Errorf("Discord HTTP %d", re.Response.StatusCode)
	}
	var network *url.Error
	if errors.As(err, &network) {
		return fmt.Errorf("%s: %w", network.Op, network.Err)
	}
	return err
}

func (r *request) t(key string, args ...string) string { return r.cat.t(r.lang, key, args...) }
func (r *request) bi(en, zh string) string {
	if r.lang == "zh_TW" {
		return zh
	}
	return en
}

func (r *request) arg(key string) string { return strings.TrimSpace(r.args[key]) }
func (r *request) say(s string) error    { _, err := r.send(&dg.MessageSend{Content: s}); return err }
func (r *request) embed(e *dg.MessageEmbed) error {
	_, err := r.send(&dg.MessageSend{Embeds: []*dg.MessageEmbed{e}})
	return err
}

func (r *request) progress(text string) error {
	m, err := r.send(&dg.MessageSend{Content: text})
	if err == nil {
		r.progressID = m.ID
	}
	return err
}

func (r *request) send(payload *dg.MessageSend) (*dg.Message, error) {
	// Command output may contain server names and member-supplied text.
	payload.AllowedMentions = &dg.MessageAllowedMentions{Parse: []dg.AllowedMentionType{}}
	opt := dg.WithContext(r.ctx)
	if payload.Embeds == nil {
		payload.Embeds = []*dg.MessageEmbed{}
	}
	if payload.Components == nil {
		payload.Components = []dg.MessageComponent{}
	}
	if r.interaction == nil {
		if id := r.progressID; id != "" {
			r.progressID = ""
			return r.S.ChannelMessageEditComplex(&dg.MessageEdit{ID: id, Channel: r.cid, Content: &payload.Content, Embeds: &payload.Embeds, Components: &payload.Components, AllowedMentions: payload.AllowedMentions}, opt)
		}
		return r.S.ChannelMessageSendComplex(r.cid, payload, opt)
	}
	if !r.responded || r.progressID != "" {
		r.progressID = ""
		m, err := r.S.InteractionResponseEdit(r.interaction, &dg.WebhookEdit{Content: &payload.Content, Embeds: &payload.Embeds, Components: &payload.Components, AllowedMentions: payload.AllowedMentions}, opt)
		if err == nil {
			r.responded = true
		}
		return m, err
	}
	followup := &dg.WebhookParams{Content: payload.Content, Embeds: payload.Embeds, Components: payload.Components, AllowedMentions: payload.AllowedMentions}
	if r.cat.byName[r.name].Ephemeral {
		followup.Flags = dg.MessageFlagsEphemeral
	}
	return r.S.FollowupMessageCreate(r.interaction, true, followup, opt)
}

func (r *request) pages(lines []string) error {
	page := ""
	for _, line := range lines {
		line = clip(line, 1900)
		if len([]rune(page+"\n"+line)) > 1950 {
			if err := r.say(page); err != nil {
				return err
			}
			page = ""
		}
		if page != "" {
			page += "\n"
		}
		page += line
	}
	if page != "" {
		return r.say(page)
	}
	return nil
}

func embed(title, desc string) *dg.MessageEmbed {
	return &dg.MessageEmbed{Title: clip(title, 256), Description: clip(desc, 4000), Color: 0x3498db}
}

func field(e *dg.MessageEmbed, k, v string) {
	if v == "" {
		v = "—"
	}
	e.Fields = append(e.Fields, &dg.MessageEmbedField{Name: clip(k, 256), Value: clip(v, 1024)})
}
