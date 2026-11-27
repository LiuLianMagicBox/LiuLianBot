package bot

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/config"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/r6"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/storage"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/testdb"
	dg "github.com/bwmarrin/discordgo"
)

type call struct {
	method, path string
	data         map[string]any
	list         []any
}

type fakeDiscord struct {
	mu     sync.Mutex
	calls  []call
	answer func(call) (int, string)
}

func (f *fakeDiscord) RoundTrip(req *http.Request) (*http.Response, error) {
	c := call{method: req.Method, path: req.URL.RequestURI()}
	if req.Body != nil {
		data, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		req.Body.Close()
		if len(data) > 0 && data[0] == '[' {
			json.Unmarshal(data, &c.list)
		} else {
			json.Unmarshal(data, &c.data)
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, c)
	code, body := 200, `{"id":"700","channel_id":"20","guild_id":"10","type":0}`
	if f.answer != nil {
		code, body = f.answer(c)
	}
	return &http.Response{StatusCode: code, Status: fmt.Sprintf("%d %s", code, http.StatusText(code)), Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}

func (f *fakeDiscord) take() []call {
	f.mu.Lock()
	defer f.mu.Unlock()
	all := f.calls
	f.calls = nil
	return all
}

func setupBot(t *testing.T, db *sql.DB) (*Bot, *fakeDiscord) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "config.json")
	if err := os.WriteFile(path, []byte(`{"token":"fixture","bot_owner":["1"],"bot_admin":["2"],"guild_admins":{"10":["4"]},"prefix":"!!"}`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	r, err := r6.Open(filepath.Join("..", "..", "..", "shared", "r6"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(root, cfg, &storage.Store{DB: db}, r)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeDiscord{}
	b.S.Client = &http.Client{Transport: f}
	b.S.State.User = &dg.User{ID: "900", Username: "Bot", Bot: true}
	return b, f
}

func addGuild(t *testing.T, b *Bot) *dg.Guild {
	t.Helper()
	g := &dg.Guild{ID: "10", Name: "Test", OwnerID: "3", Roles: []*dg.Role{{ID: "10", Name: "everyone"}, {ID: "16", Name: "Admin", Permissions: dg.PermissionAdministrator, Position: 5}, {ID: "17", Name: "Players", Position: 1}}, Channels: []*dg.Channel{{ID: "20", GuildID: "10", Type: dg.ChannelTypeGuildText}, {ID: "21", GuildID: "10", Type: dg.ChannelTypeGuildVoice}}, MemberCount: 7}
	for _, id := range []string{"1", "2", "3", "4", "5", "6", "900"} {
		m := &dg.Member{GuildID: "10", User: &dg.User{ID: id, Username: "member" + id}}
		if id == "5" || id == "900" {
			m.Roles = []string{"16"}
		}
		g.Members = append(g.Members, m)
	}
	if err := b.S.State.GuildAdd(g); err != nil {
		t.Fatal(err)
	}
	return g
}

func interaction(name, user string, opts ...*dg.ApplicationCommandInteractionDataOption) *dg.Interaction {
	return &dg.Interaction{ID: "800", AppID: "900", Token: "fixture", ChannelID: "20", User: &dg.User{ID: user}, Type: dg.InteractionApplicationCommand, Data: dg.ApplicationCommandInteractionData{Name: name, Options: opts}}
}

func TestAllPrefixAndSlashEntrypoints(t *testing.T) {
	b, f := setupBot(t, nil)
	defer b.cancel()
	if len(b.cat.list) != 37 || len(b.cat.commands("en")) != 37 {
		t.Fatal("incorrect command count")
	}
	for _, spec := range b.cat.list {
		t.Run(spec.Name, func(t *testing.T) {
			b.prefix(&dg.Message{ChannelID: "20", Author: &dg.User{ID: "6"}, Content: "!!" + spec.Name})
			calls := f.take()
			if len(calls) == 0 || calls[0].method != "POST" {
				t.Fatalf("prefix produced no response: %v", calls)
			}
			b.interaction(interaction(spec.Name, "6"))
			calls = f.take()
			if len(calls) < 2 || calls[0].data["type"] != float64(dg.InteractionResponseDeferredChannelMessageWithSource) || calls[1].method != "PATCH" {
				t.Fatalf("slash interaction was not acknowledged and edited: %+v", calls)
			}
		})
	}
	cfg, _ := b.cfg.Current()
	g := addGuild(t, b)
	for i, m := range g.Members[:6] {
		want := []string{"owner", "admin", "guild_owner", "guild_admin", "guild_admin", "user"}[i]
		if got := level(cfg, g, m, m.User.ID); got != want {
			t.Fatal(got, want)
		}
	}
	if allowed("guild_owner", "admin") || allowed("owner", "guild_owner") || allowed("guild_admin", "user") || !allowed("guild_admin", "admin") {
		t.Fatal("permission inheritance")
	}
	commands := b.cat.commands("en")
	for _, c := range commands {
		if (*c.DescriptionLocalizations)[dg.ChineseTW] == "" {
			t.Fatal("missing Chinese command description", c.Name)
		}
		for _, o := range c.Options {
			if o.Description == "" || o.DescriptionLocalizations[dg.ChineseTW] == "" {
				t.Fatal("missing localized option", c.Name, o.Name)
			}
		}
		if c.Name == "setprivatevoice" && (!slices.Equal(c.Options[0].ChannelTypes, []dg.ChannelType{dg.ChannelTypeGuildVoice}) || c.Options[0].Required) {
			t.Fatal(c)
		}
		if c.Name == "mapveto" && len(c.Options[2].Choices) != 4 {
			t.Fatal(c)
		}
	}
}

func TestSharedCommandsWithDatabaseAndVeto(t *testing.T) {
	db, _ := testdb.New(t)
	if err := storage.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	b, f := setupBot(t, db)
	g := addGuild(t, b)
	t.Cleanup(func() { b.cancel(); b.wg.Wait() })
	direct := func(name string) {
		b.prefix(&dg.Message{GuildID: "10", ChannelID: "20", Author: g.Members[2].User, Member: g.Members[2], Content: "!!" + name})
	}
	direct("setprivatevoice <#21>")
	if got, err := b.db.Trigger(b.ctx, "10"); err != nil || got != "21" {
		t.Fatal(got, err)
	}
	direct("setrollerchannel <#20> channel")
	direct("setrollermode dm")
	if got, dm, err := b.db.RollChannel(b.ctx, "10"); err != nil || got != "20" || !dm {
		t.Fatal(got, dm, err)
	}
	direct("setselfrole <@&16>")
	direct("setselfrole <@&17>")
	roles, err := b.db.Roles(b.ctx, "10")
	if err != nil || len(roles) != 1 || roles[0].ID != "17" {
		t.Fatal(roles, err)
	}
	f.take()
	i := interaction("announce", "3", &dg.ApplicationCommandInteractionDataOption{Name: "content", Value: "Meet in <#21> please", Type: dg.ApplicationCommandOptionString})
	i.User = nil
	i.Member = g.Members[2]
	i.GuildID = "10"
	b.interaction(i)
	calls := f.take()
	if !slices.ContainsFunc(calls, func(c call) bool {
		return c.method == "POST" && c.data["content"] == "Meet in <#21> please" && strings.Contains(c.path, "/channels/20/messages")
	}) {
		t.Fatal(calls)
	}
	direct("mapveto <@3> <@4> Ranked")
	calls = f.take()
	if len(calls) == 0 {
		t.Fatal("missing map veto")
	}
	b.uiMu.Lock()
	var p *panel
	for _, x := range b.panels {
		if x.kind == "veto" {
			p = x
		}
	}
	b.uiMu.Unlock()
	if p == nil {
		t.Fatal(calls)
	}
	press := func(user string, turn int) {
		b.component(&dg.Interaction{Type: dg.InteractionMessageComponent, GuildID: "10", ChannelID: "20", Message: &dg.Message{ID: "700"}, User: &dg.User{ID: user}, Data: dg.MessageComponentInteractionData{CustomID: "ll/" + p.key + "/" + strconv.Itoa(turn) + "/0"}})
	}
	press("4", 0)
	if len(p.maps) != 5 {
		t.Fatal("wrong captain accepted")
	}
	press("3", 0)
	press("3", 0)
	if len(p.maps) != 4 {
		t.Fatal("stale click accepted")
	}
	press("4", 1)
	press("3", 2)
	press("4", 3)
	if !p.done || len(p.maps) != 1 {
		t.Fatal("veto did not finish")
	}
	direct("setlang zh_TW")
	cfg, _ := b.cfg.Current()
	if cfg.Language("10") != "zh_TW" {
		t.Fatal("language change was lost")
	}
}

type mockDelivery struct {
	next        *storage.Announcement
	status, id  string
	failReceipt bool
}

func (m *mockDelivery) Recover(context.Context) error { return nil }
func (m *mockDelivery) Claim(context.Context) (*storage.Announcement, error) {
	a := m.next
	m.next = nil
	return a, nil
}

func (m *mockDelivery) Finish(_ context.Context, _ *storage.Announcement, status, id string) error {
	if status == "sent" && m.failReceipt {
		m.failReceipt = false
		return errors.New("temporary database failure")
	}
	m.status = status
	m.id = id
	return nil
}

func TestAnnouncementDeliveryReceipts(t *testing.T) {
	s, _ := dg.New("Bot fixture")
	f := &fakeDiscord{}
	s.Client = &http.Client{Transport: f}
	item := &storage.Announcement{ID: 7, Guild: "10", Channel: "20", Token: "claim", Content: "Scheduled"}
	repo := &mockDelivery{next: item, failReceipt: true}
	d := dispatcher{repo: repo, s: s, receipts: map[string]receipt{}}
	if d.cycle(context.Background()) == nil {
		t.Fatal("receipt failure not reported")
	}
	if err := d.cycle(context.Background()); err != nil {
		t.Fatal(err)
	}
	calls := f.take()
	var posts int
	for _, c := range calls {
		if c.method == "POST" {
			posts++
			if c.data["nonce"] != "llann:7" || c.data["enforce_nonce"] != true {
				t.Fatal(c)
			}
		}
	}
	if posts != 1 || repo.id != "700" || repo.status != "sent" {
		t.Fatal(posts, repo)
	}
	s.MaxRestRetries = 0
	f.answer = func(c call) (int, string) {
		if c.method == "POST" {
			return 500, `{"message":"ambiguous"}`
		}
		return 200, `{"id":"20","guild_id":"10"}`
	}
	repo.next = item
	if err := d.cycle(context.Background()); err != nil || repo.status != "review" {
		t.Fatal(err, repo.status)
	}
	f.answer = func(c call) (int, string) { return 200, `{"id":"20","guild_id":"99"}` }
	repo.next = item
	if err := d.cycle(context.Background()); err != nil || repo.status != "review" {
		t.Fatal(err, repo.status)
	}
}

func TestAuditActionAndOldMessage(t *testing.T) {
	b, f := setupBot(t, nil)
	defer b.cancel()
	now := strconv.FormatInt((time.Now().UnixMilli()-1420070400000)<<22, 10)
	f.answer = func(c call) (int, string) {
		if strings.Contains(c.path, "action_type=") {
			return 200, `{"audit_log_entries":[]}`
		}
		return 200, fmt.Sprintf(`{"audit_log_entries":[{"id":%q,"target_id":"20","user_id":"42","action_type":26}]}`, now)
	}
	if id := b.actor(b.ctx, "10", "20", []int{26}); id != "42" {
		t.Fatal(id)
	}
	for i := range 1001 {
		b.logs.remember(&dg.Message{ID: strconv.Itoa(i), GuildID: "10", Content: "before"})
	}
	if _, ok := b.logs.messages["0"]; ok || len(b.logs.messages) != 1000 {
		t.Fatal("message cache bound")
	}
}

func TestLocalizedAuditChangesAndRollModes(t *testing.T) {
	b, _ := setupBot(t, nil)
	defer b.cancel()
	before := &dg.Channel{ID: "20", GuildID: "10", Name: "before", Type: dg.ChannelTypeGuildVoice, Bitrate: 64000}
	after := *before
	after.Name, after.Bitrate = "after", 96000
	after.PermissionOverwrites = []*dg.PermissionOverwrite{{ID: "10", Deny: dg.PermissionViewChannel}}
	record := channelRecord(&after, before, "update", 11)
	var lines []string
	for _, change := range record.changes {
		lines = append(lines, b.cat.t("zh_TW", change.key, "old", change.old, "new", change.new))
	}
	if len(lines) != 3 || !strings.Contains(lines[0], "before") || !strings.Contains(lines[1], "96") || strings.Contains(lines[2], "channel_update_") || !slices.Contains(record.actions, 14) {
		t.Fatal(lines, record.actions)
	}
	old := &dg.Member{GuildID: "10", User: &dg.User{ID: "3"}, Roles: []string{"4", "8"}}
	member := *old
	member.Roles = []string{"9", "4"}
	record = b.memberRecord(&dg.GuildMemberUpdate{Member: &member, BeforeUpdate: old})
	if len(record.changes) != 2 || record.changes[0].new != "<@&9>" || record.changes[1].new != "<@&8>" {
		t.Fatal(record.changes)
	}
	for _, result := range []string{b.rollText("en", "Map", true), b.rollText("en", "Map", false)} {
		if !slices.ContainsFunc([]string{"Bomb", "Secure Area", "Hostage"}, func(mode string) bool { return strings.HasSuffix(result, mode) }) {
			t.Fatal(result)
		}
	}
}

func TestOwnerOnlyRestartAndProgressEdits(t *testing.T) {
	b, f := setupBot(t, nil)
	defer b.cancel()
	cfg, _ := b.cfg.Current()
	r := &request{Bot: b, cfgNow: cfg, user: &dg.User{ID: "1"}, cid: "20", lang: "en", name: "update"}
	if err := r.progress("building"); err != nil {
		t.Fatal(err)
	}
	p := &panel{kind: "restart", owner: "1", sha: strings.Repeat("b", 40)}
	if err := r.panel(p, r.cid); err != nil {
		t.Fatal(err)
	}
	calls := f.take()
	if len(calls) != 2 || calls[0].method != "POST" || calls[1].method != "PATCH" || !strings.HasSuffix(calls[1].path, "/messages/700") {
		t.Fatal(calls)
	}
	press := func(user string) {
		b.component(&dg.Interaction{Type: dg.InteractionMessageComponent, ChannelID: r.cid, Message: &dg.Message{ID: p.message}, User: &dg.User{ID: user}, Data: dg.MessageComponentInteractionData{CustomID: "ll/" + p.key + "/0/yes"}})
	}
	press("6")
	press("1") // This build has not been staged.
	if p.done || len(b.restart) != 0 {
		t.Fatal("unconfirmed restart")
	}
	dir := filepath.Join(b.updater.Root, "build")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "active"), []byte(p.sha), 0644); err != nil {
		t.Fatal(err)
	}
	press("1")
	press("1")
	if !p.done || len(b.restart) != 1 {
		t.Fatal("expected one owner-authorized restart")
	}

	r.interaction = interaction("r6update", "1")
	if err := r.progress("refreshing"); err != nil {
		t.Fatal(err)
	}
	f.take()
	if err := r.say("updated"); err != nil {
		t.Fatal(err)
	}
	calls = f.take()
	if len(calls) != 1 || calls[0].method != "PATCH" || !strings.Contains(calls[0].path, "/messages/@original") {
		t.Fatal(calls)
	}
}
