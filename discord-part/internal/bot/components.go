package bot

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	dg "github.com/bwmarrin/discordgo"
)

type panel struct {
	mu                                                             sync.Mutex
	key, kind, guild, channel, message, lang, owner, sha, playlist string
	dm, done                                                       bool
	captains, maps, bans                                           []string
	expires                                                        time.Time
}

func (p *panel) local(en, zh string) string {
	if p.lang == "zh_TW" {
		return zh
	}
	return en
}

func (p *panel) payload(b *Bot) *dg.MessageSend {
	msg := &dg.MessageSend{}
	row := dg.ActionsRow{}
	button := func(label, value string, style dg.ButtonStyle) {
		row.Components = append(row.Components, dg.Button{Label: clip(label, 80), Style: style, CustomID: "ll/" + p.key + "/" + strconv.Itoa(len(p.bans)) + "/" + value})
	}
	switch p.kind {
	case "roll":
		msg.Content = b.cat.t(p.lang, "roller_prompt")
		button(b.cat.t(p.lang, "r6_attack"), "Att", dg.PrimaryButton)
		button(b.cat.t(p.lang, "r6_defense"), "Def", dg.DangerButton)
		button(p.local("Map", "地圖"), "Map", dg.SecondaryButton)
	case "veto":
		if len(p.maps) == 1 {
			msg.Content = p.playlist + " · " + p.local("Final map", "最終地圖") + " **" + p.maps[0] + "**"
		} else {
			msg.Content = p.playlist + " · <@" + p.captains[len(p.bans)%2] + "> " + p.local("choose a map to ban.", "請禁用一張地圖。")
			for i, m := range p.maps {
				button(m, strconv.Itoa(i), dg.SecondaryButton)
			}
		}
		if len(p.bans) > 0 {
			msg.Content += "\n" + strings.Join(p.bans, " → ")
		}
	case "restart":
		msg.Content = p.local("Verified build ready", "已驗證及編譯新版本") + " · " + p.sha[:12]
		button(p.local("Restart", "重啟"), "yes", dg.DangerButton)
		button(p.local("Later", "稍後"), "no", dg.SecondaryButton)
	}
	if len(row.Components) > 0 {
		msg.Components = []dg.MessageComponent{row}
	}
	return msg
}

func (r *request) panel(p *panel, ch string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.key = randomID()
	p.guild = r.gid
	p.channel = ch
	p.lang = r.lang
	p.expires = time.Now().Add(5 * time.Minute)
	if p.kind == "roll" {
		p.expires = time.Now().Add(time.Minute)
	}
	r.uiMu.Lock()
	r.panels[p.key] = p
	r.uiMu.Unlock()
	var m *dg.Message
	var err error
	if ch == r.cid && r.name != "setrollerchannel" {
		m, err = r.send(p.payload(r.Bot))
	} else {
		m, err = r.S.ChannelMessageSendComplex(ch, p.payload(r.Bot), dg.WithContext(r.ctx))
	}
	if err != nil {
		r.drop(p.key)
		return err
	}
	p.message = m.ID
	return nil
}

func (b *Bot) drop(key string) { b.uiMu.Lock(); delete(b.panels, key); b.uiMu.Unlock() }
func (b *Bot) expirePanels() {
	b.uiMu.Lock()
	var all []*panel
	for _, p := range b.panels {
		all = append(all, p)
	}
	b.uiMu.Unlock()
	for _, p := range all {
		p.mu.Lock()
		if !p.done && !time.Now().Before(p.expires) {
			p.done = true
			b.drop(p.key)
			empty := []dg.MessageComponent{}
			edit := &dg.MessageEdit{ID: p.message, Channel: p.channel, Components: &empty}
			if p.kind == "veto" {
				msg := p.playlist + " · " + p.local("Selection timed out.", "選圖逾時，請重新開始。")
				edit.Content = &msg
			}
			b.work(func() {
				_, err := b.S.ChannelMessageEditComplex(edit, dg.WithContext(b.ctx))
				if status(err) != 404 {
					report("expire buttons", err)
				}
			})
		}
		p.mu.Unlock()
	}
}

func (b *Bot) component(i *dg.Interaction) {
	parts := strings.Split(i.MessageComponentData().CustomID, "/")
	if len(parts) != 4 || parts[0] != "ll" {
		return
	}
	respond := func(kind dg.InteractionResponseType, data *dg.InteractionResponseData) error {
		return b.S.InteractionRespond(i, &dg.InteractionResponse{Type: kind, Data: data}, dg.WithContext(b.ctx))
	}
	private := func(text string) {
		report("component response", respond(dg.InteractionResponseChannelMessageWithSource, &dg.InteractionResponseData{Content: text, Flags: dg.MessageFlagsEphemeral}))
	}
	b.uiMu.Lock()
	p := b.panels[parts[1]]
	b.uiMu.Unlock()
	if p == nil {
		private("Expired / 已逾時")
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	user := i.User
	if i.Member != nil {
		user = i.Member.User
	}
	if user == nil || i.Message == nil || i.Message.ID != p.message || i.GuildID != p.guild || i.ChannelID != p.channel || p.done || !time.Now().Before(p.expires) {
		private(p.local("Expired.", "已逾時。"))
		return
	}
	switch p.kind {
	case "roll":
		if !slices.Contains([]string{"Att", "Def", "Map"}, parts[3]) {
			return
		}
		text := b.rollText(p.lang, parts[3], true)
		p.expires = time.Now().Add(time.Minute)
		if !p.dm {
			private(text)
			return
		}
		if err := respond(dg.InteractionResponseDeferredChannelMessageWithSource, &dg.InteractionResponseData{Flags: dg.MessageFlagsEphemeral}); err != nil {
			return
		}
		text = b.sendRollDM(user.ID, p.lang, text)
		_, err := b.S.InteractionResponseEdit(i, &dg.WebhookEdit{Content: &text}, dg.WithContext(b.ctx))
		report("roll DM response", err)
	case "veto":
		idx, err := strconv.Atoi(parts[3])
		if err != nil || idx < 0 || idx >= len(p.maps) || parts[2] != strconv.Itoa(len(p.bans)) {
			private(p.local("That turn has ended.", "這輪已結束。"))
			return
		}
		if user.ID != p.captains[len(p.bans)%2] {
			private(p.local("Wait for your turn.", "請等候你的回合。"))
			return
		}
		old := slices.Clone(p.maps)
		p.bans = append(p.bans, p.maps[idx])
		p.maps = slices.Delete(p.maps, idx, idx+1)
		msg := p.payload(b)
		err = respond(dg.InteractionResponseUpdateMessage, &dg.InteractionResponseData{Content: msg.Content, Components: msg.Components})
		if err != nil {
			p.maps = old
			p.bans = p.bans[:len(p.bans)-1]
			report("update veto", err)
			return
		}
		p.expires = time.Now().Add(5 * time.Minute)
		if len(p.maps) == 1 {
			p.done = true
			b.drop(p.key)
		}
	case "restart":
		c, err := b.cfg.Current()
		if err != nil || user.ID != p.owner || !c.Owner(user.ID) {
			private(p.local("Only the requesting bot owner can use this button.", "只有發起更新的 Bot 擁有者可操作。"))
			return
		}
		restart := parts[3] == "yes"
		text := p.local("Restart postponed.", "已延後重啟。")
		if restart {
			data, e := os.ReadFile(filepath.Join(b.updater.Root, "build", "active"))
			if e != nil || strings.TrimSpace(string(data)) != p.sha {
				private(p.local("A newer build has been prepared.", "已有較新的版本。"))
				return
			}
			text = p.local("Restarting…", "正在重啟…")
		}
		if err = respond(dg.InteractionResponseUpdateMessage, &dg.InteractionResponseData{Content: text, Components: []dg.MessageComponent{}}); err != nil {
			return
		}
		p.done = true
		b.drop(p.key)
		if restart {
			b.requestRestart()
		}
	}
}

func (b *Bot) requestRestart() {
	select {
	case b.restart <- struct{}{}:
	default:
	}
}

func updateCommand(r *request) error {
	if r.cfgNow.Updater.Repo == "" {
		return r.say(r.bi("Configure updater.github_repo first.", "請先設定 updater.github_repo。"))
	}
	if err := r.progress(r.bi("Verifying and building the release…", "正在驗證及編譯新版本…")); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(r.ctx, 12*time.Minute)
	defer cancel()
	sha, err := r.updater.Prepare(ctx, r.cfgNow.Updater)
	if err != nil {
		return r.say(fmt.Sprintf(r.bi("Update stopped: %v", "更新已停止：%v"), err))
	}
	if r.cfgNow.Updater.AutoRestart {
		if err = r.say(r.bi("Restarting with verified build ", "正在重啟並使用已驗證版本 ") + sha[:12]); err == nil {
			r.requestRestart()
		}
		return err
	}
	return r.panel(&panel{kind: "restart", owner: r.user.ID, sha: sha}, r.cid)
}
