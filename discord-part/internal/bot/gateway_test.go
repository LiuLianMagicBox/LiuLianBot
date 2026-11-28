package bot

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/storage"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/testdb"
	dg "github.com/bwmarrin/discordgo"
	"github.com/gorilla/websocket"
)

func eventually(t *testing.T, check func() bool) {
	t.Helper()
	until := time.Now().Add(10 * time.Second)
	for time.Now().Before(until) {
		if check() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out waiting for event")
}

func TestGatewayReconnectAndLogFlush(t *testing.T) {
	db, _ := testdb.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := storage.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	b, f := setupBot(t, db)
	if err := b.db.SetLog(ctx, "10", "all", "20"); err != nil {
		t.Fatal(err)
	}
	reconnect := make(chan struct{})
	resumed := make(chan struct{})
	stopServer := make(chan struct{})
	var connects, registrations atomic.Int32
	up := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		n := connects.Add(1)
		ws.WriteJSON(map[string]any{"op": 10, "d": map[string]int{"heartbeat_interval": 60000}})
		var auth struct{ Op int }
		if ws.ReadJSON(&auth) != nil {
			return
		}
		send := func(seq int, name string, d any) { ws.WriteJSON(map[string]any{"op": 0, "s": seq, "t": name, "d": d}) }
		if n == 1 {
			if auth.Op != 2 {
				t.Errorf("expected identify, got %d", auth.Op)
			}
			send(1, "READY", map[string]any{"v": 9, "session_id": "fixture", "user": map[string]any{"id": "900", "username": "Bot", "bot": true}, "guilds": []any{map[string]any{"id": "10", "unavailable": true}}})
			send(2, "GUILD_CREATE", map[string]any{"id": "10", "name": "Fixture", "owner_id": "3", "roles": []any{}, "channels": []any{map[string]any{"id": "20", "name": "general", "type": 0}}})
			send(3, "MESSAGE_CREATE", map[string]any{"id": "55", "guild_id": "10", "channel_id": "20", "content": "!!help", "author": map[string]any{"id": "3", "username": "owner"}})
			send(4, "MESSAGE_UPDATE", map[string]any{"id": "55", "guild_id": "10", "channel_id": "20", "content": "edited"})
			select {
			case <-reconnect:
			case <-stopServer:
			}
			return
		}
		if auth.Op != 6 {
			t.Errorf("expected resume, got %d", auth.Op)
		}
		send(5, "RESUMED", map[string]any{})
		if n == 2 {
			close(resumed)
		}
		<-stopServer
	}))
	defer server.Close()
	defer close(stopServer)
	f.answer = func(c call) (int, string) {
		switch {
		case strings.HasSuffix(c.path, "/gateway"):
			return 200, fmt.Sprintf(`{"url":%q}`, "ws"+strings.TrimPrefix(server.URL, "http"))
		case c.method == "PUT" && strings.Contains(c.path, "/commands"):
			if len(c.list) != 38 {
				t.Errorf("registered %d commands", len(c.list))
			}
			registrations.Add(1)
			return 200, "[]"
		default:
			return 200, `{"id":"700","channel_id":"20"}`
		}
	}
	done := make(chan error, 1)
	go func() { _, err := b.Run(ctx); done <- err }()
	eventually(t, func() bool {
		b.logs.batchMu.Lock()
		defer b.logs.batchMu.Unlock()
		return registrations.Load() == 1 && len(b.logs.batches["20"]) > 0
	})
	close(reconnect)
	select {
	case <-resumed:
	case <-time.After(10 * time.Second):
		t.Fatal("gateway session did not resume")
	}
	var recorded int
	eventually(t, func() bool {
		err := db.QueryRow("SELECT command_count FROM guild_activity_stats WHERE guild_id=10").Scan(&recorded)
		return err == nil && recorded == 1
	})
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(12 * time.Second):
		t.Fatal("shutdown timed out")
	}
	if registrations.Load() != 1 {
		t.Fatal("duplicate registrations", registrations.Load())
	}
	var logFound bool
	for _, c := range f.take() {
		blob, _ := json.Marshal(c.data)
		if strings.Contains(string(blob), "Message Edited") && strings.Contains(string(blob), "!!help") && strings.Contains(string(blob), "edited") {
			logFound = true
		}
	}
	if !logFound {
		t.Fatal("edited-message before/after not flushed")
	}
}

func TestPrivateVoiceCreateTransferAndCleanup(t *testing.T) {
	db, _ := testdb.New(t)
	ctx := context.Background()
	if err := storage.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	b, f := setupBot(t, db)
	defer b.cancel()
	g := addGuild(t, b)
	if err := b.db.SetTrigger(ctx, "10", "21", "3"); err != nil {
		t.Fatal(err)
	}
	g.VoiceStates = []*dg.VoiceState{{GuildID: "10", ChannelID: "21", UserID: "3"}}
	f.answer = func(c call) (int, string) {
		switch {
		case c.method == "POST" && strings.HasSuffix(c.path, "/channels"):
			return 200, `{"id":"22","guild_id":"10","name":"private","type":2}`
		default:
			return 200, `{"id":"700"}`
		}
	}
	if err := b.enterVoice("10", "3", "21"); err != nil {
		t.Fatal(err)
	}
	id, err := b.db.OwnedChannel(ctx, "10", "3")
	if err != nil || id != "22" {
		t.Fatal(id, err)
	}
	calls := f.take()
	if !slices.ContainsFunc(calls, func(c call) bool { return c.method == "PATCH" && c.data["channel_id"] == "22" }) {
		t.Fatal("user was not moved", calls)
	}
	target := &dg.Channel{ID: "22", GuildID: "10", Name: "Private", Type: dg.ChannelTypeGuildVoice}
	if err = b.S.State.ChannelAdd(target); err != nil {
		t.Fatal(err)
	}
	g.VoiceStates = []*dg.VoiceState{{GuildID: "10", ChannelID: "22", UserID: "4"}}
	cfg, _ := b.cfg.Current()
	r := &request{Bot: b, cfgNow: cfg, gid: "10", cid: "20", user: g.Members[2].User, args: map[string]string{"user": "4"}, lang: "en"}
	if err = transferVoice(r); err != nil {
		t.Fatal(err)
	}
	if id, err = b.db.OwnedChannel(ctx, "10", "4"); err != nil || id != "22" {
		t.Fatal("transfer not persisted", id, err)
	}
	if err = b.removeEmpty("10", "22"); err != nil {
		t.Fatal(err)
	}
	if id, _ = b.db.OwnedChannel(ctx, "10", "4"); id != "22" {
		t.Fatal("deleted an occupied channel")
	}
	// A database failure after granting the new owner restores both overwrites.
	if _, err = db.Exec("CREATE TRIGGER reject_transfer BEFORE UPDATE ON private_voice_channels FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='fixture failure'"); err != nil {
		t.Fatal(err)
	}
	r.user = g.Members[3].User
	r.args["user"] = "3"
	g.VoiceStates[0].UserID = "3"
	f.take()
	if err = transferVoice(r); err == nil {
		t.Fatal("accepted failed transfer")
	}
	calls = f.take()
	if !slices.ContainsFunc(calls, func(c call) bool { return c.method == "DELETE" && strings.HasSuffix(c.path, "/permissions/3") }) {
		t.Fatal("missing compensation", calls)
	}
	g.VoiceStates = nil
	if err = b.removeEmpty("10", "22"); err != nil {
		t.Fatal(err)
	}
	if id, _ = b.db.OwnedChannel(ctx, "10", "4"); id != "" {
		t.Fatal("left an empty channel record")
	}
}
