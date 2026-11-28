package bot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/config"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/r6"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/storage"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/update"
	dg "github.com/bwmarrin/discordgo"
)

type Bot struct {
	S               *dg.Session
	cfg             *config.Store
	db              *storage.Store
	r6              *r6.Catalog
	cat             catalog
	updater         update.Updater
	ctx             context.Context
	cancel          context.CancelFunc
	restart         chan struct{}
	start           time.Time
	life            sync.Mutex
	stopping        bool
	wg              sync.WaitGroup
	ready           sync.Once
	syncMu, voiceMu sync.Mutex
	uiMu            sync.Mutex
	panels          map[string]*panel
	logs            logState
	delivery        *dispatcher
	toolbox         *tbBridge
}

func New(root string, cs *config.Store, db *storage.Store, r *r6.Catalog) (*Bot, error) {
	cfg, err := cs.Current()
	if err != nil {
		return nil, err
	}
	if cfg.Token == "" || cfg.Token == "your-token-here" {
		return nil, errors.New("set token in the bot configuration")
	}
	s, err := dg.New("Bot " + cfg.Token)
	if err != nil {
		return nil, err
	}
	cat, err := loadCatalog()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	b := &Bot{S: s, db: db, cfg: cs, r6: r, cat: cat, updater: update.Updater{Root: root}, ctx: ctx, cancel: cancel, start: time.Now(), restart: make(chan struct{}, 1), panels: map[string]*panel{}}
	b.logs.init()
	b.delivery = &dispatcher{repo: db, s: s, receipts: map[string]receipt{}}
	s.Identify.Intents = dg.IntentsGuilds | dg.IntentsGuildMembers | dg.IntentsGuildBans | dg.IntentsGuildVoiceStates | dg.IntentsGuildMessages | dg.IntentsDirectMessages | dg.IntentsMessageContent
	s.SyncEvents = true
	s.AddHandler(b.gateway)
	if err := b.initToolbox(root); err != nil {
		slog.Error("ToolBox configuration unavailable", "error", err)
	}
	return b, nil
}

func (b *Bot) work(f func()) {
	b.life.Lock()
	defer b.life.Unlock()
	if !b.stopping {
		b.wg.Add(1)
		go func() { defer b.wg.Done(); f() }()
	}
}

func (b *Bot) Run(ctx context.Context) (bool, error) {
	if b.toolbox != nil {
		if err := b.toolbox.start(b); err != nil {
			slog.Error("ToolBox listener unavailable", "error", err)
			b.toolbox = nil
		}
	}
	if err := b.S.Open(); err != nil {
		b.shutdown()
		return false, err
	}
	restart := false
	select {
	case <-ctx.Done():
	case <-b.restart:
		restart = true
	}
	b.shutdown()
	return restart, nil
}

func (b *Bot) shutdown() {
	b.life.Lock()
	b.stopping = true
	b.life.Unlock()
	b.cancel()
	b.wg.Wait()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	slog.Info("flushing Discord logs before shutdown")
	report("flush delivery receipts", b.delivery.flushReceipts(ctx))
	b.flush(ctx)
	b.S.Close()
}

func (b *Bot) gateway(_ *dg.Session, ev any) {
	switch e := ev.(type) {
	case *dg.Ready:
		slog.Info("Discord login successful", "user", e.User.Username, "user_id", e.User.ID)
		b.ready.Do(func() { b.work(func() { b.register(e.User.ID) }); b.work(b.background) })
		b.logs.initialGuilds(e.Guilds)
		b.work(func() {
			c, err := b.cfg.Current()
			if err != nil {
				return
			}
			kind := map[string]dg.ActivityType{"listening": dg.ActivityTypeListening, "watching": dg.ActivityTypeWatching, "streaming": dg.ActivityTypeStreaming, "competing": dg.ActivityTypeCompeting}[strings.ToLower(c.Activity.Type)]
			if c.Activity.Name != "" {
				report("presence", b.S.UpdateStatusComplex(dg.UpdateStatusData{Status: "online", Activities: []*dg.Activity{{Name: c.Activity.Name, Type: kind, URL: c.Activity.URL}}}))
			}
		})
	case *dg.InteractionCreate:
		b.work(func() { b.interaction(e.Interaction) })
	case *dg.MessageCreate:
		if e.Author == nil {
			return
		}
		b.logs.remember(e.Message)
		if e.Author.Bot {
			return
		}
		b.work(func() { b.prefix(e.Message) })
	case *dg.VoiceStateUpdate:
		if e.VoiceState == nil {
			return
		}
		before := ""
		if e.BeforeUpdate != nil {
			before = e.BeforeUpdate.ChannelID
		}
		if before != e.ChannelID {
			guild, user, after := e.GuildID, e.UserID, e.ChannelID
			b.work(func() {
				if after != "" {
					report("voice statistic", b.db.Count(b.ctx, guild, true))
				}
				b.voiceChange(guild, user, before, after)
			})
		}
		b.logEvent(ev)
	default:
		b.logEvent(ev)
	}
}

func (b *Bot) register(app string) {
	for b.ctx.Err() == nil {
		c, err := b.cfg.Current()
		if err == nil {
			_, err = b.S.ApplicationCommandBulkOverwrite(app, "", b.cat.commands(c.DefaultLanguage), dg.WithContext(b.ctx))
		}
		if err == nil {
			return
		}
		report("register slash commands", err)
		select {
		case <-b.ctx.Done():
			return
		case <-time.After(30 * time.Second):
		}
	}
}

func (b *Bot) background() {
	poll := time.NewTicker(15 * time.Second)
	flush := time.NewTicker(10 * time.Second)
	panels := time.NewTicker(time.Second)
	clean := time.NewTicker(24 * time.Hour)
	defer poll.Stop()
	defer flush.Stop()
	defer panels.Stop()
	defer clean.Stop()
	// Dispatch in one dedicated worker, independently from component timeouts.
	b.work(func() {
		for {
			report("dispatch announcements", b.delivery.cycle(b.ctx))
			select {
			case <-b.ctx.Done():
				return
			case <-poll.C:
			}
		}
	})
	for {
		select {
		case <-b.ctx.Done():
			return
		case <-flush.C:
			ctx, cancel := context.WithTimeout(context.WithoutCancel(b.ctx), 12*time.Second)
			b.flush(ctx)
			cancel()
		case <-panels.C:
			b.expirePanels()
		case <-clean.C:
			b.work(func() { b.cleanupVoice("") })
		}
	}
}

func report(operation string, err error) {
	if err != nil && !errors.Is(err, context.Canceled) {
		slog.Error(operation, "error", safeDiscordError(err))
	}
}

func (b *Bot) self() string {
	b.S.State.RLock()
	defer b.S.State.RUnlock()
	if b.S.State.User == nil {
		return ""
	}
	return b.S.State.User.ID
}

func cloneValues[T any](in []*T) []*T {
	out := make([]*T, 0, len(in))
	for _, p := range in {
		if p != nil {
			v := *p
			out = append(out, &v)
		}
	}
	return out
}

// DiscordGo returns pointers to its live cache. Copy the fields used outside the state lock.
func (b *Bot) guild(id string) *dg.Guild {
	if id == "" {
		return nil
	}
	g, err := b.S.State.Guild(id)
	if err != nil {
		return nil
	}
	b.S.State.RLock()
	defer b.S.State.RUnlock()
	out := *g
	out.Roles = cloneValues(g.Roles)
	out.Channels = cloneValues(g.Channels)
	out.VoiceStates = cloneValues(g.VoiceStates)
	out.Members = nil
	return &out
}

func (b *Bot) member(guild, user string) (*dg.Member, error) {
	if m, err := b.S.State.Member(guild, user); err == nil {
		b.S.State.RLock()
		v := *m
		v.Roles = slices.Clone(m.Roles)
		if m.User != nil {
			u := *m.User
			v.User = &u
		}
		b.S.State.RUnlock()
		return &v, nil
	}
	return b.S.GuildMember(guild, user, dg.WithContext(b.ctx))
}

func channel(g *dg.Guild, id string) *dg.Channel {
	if g != nil {
		for _, ch := range g.Channels {
			if ch.ID == id {
				return ch
			}
		}
	}
	return nil
}

func role(g *dg.Guild, id string) *dg.Role {
	if g != nil {
		for _, r := range g.Roles {
			if r.ID == id {
				return r
			}
		}
	}
	return nil
}

func guildPermissions(g *dg.Guild, m *dg.Member) int64 {
	if g == nil || m == nil || m.User == nil {
		return 0
	}
	if g.OwnerID == m.User.ID {
		return dg.PermissionAll
	}
	var v int64
	for _, r := range g.Roles {
		if r.ID == g.ID || slices.Contains(m.Roles, r.ID) {
			v |= r.Permissions
		}
	}
	if v&dg.PermissionAdministrator != 0 {
		return dg.PermissionAll
	}
	return v
}

func level(cfg config.Config, g *dg.Guild, m *dg.Member, user string) string {
	if cfg.Owner(user) {
		return "owner"
	}
	if g != nil && g.OwnerID == user {
		return "guild_owner"
	}
	if cfg.Admin(user) {
		return "admin"
	}
	if g != nil && (cfg.GuildAdmin(g.ID, user) || guildPermissions(g, m)&dg.PermissionAdministrator != 0) {
		return "guild_admin"
	}
	return "user"
}

func allowed(group, lv string) bool {
	return group == "user" || lv == "owner" || (group == "guild_owner" && lv == "guild_owner") || (group == "guild_admin" && lv != "user")
}

func randomID() string { return fmt.Sprintf("%016x", rand.Uint64()) }
