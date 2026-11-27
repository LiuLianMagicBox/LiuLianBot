package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/storage"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/testdb"
	dg "github.com/bwmarrin/discordgo"
)

func TestMessageLogDetails(t *testing.T) {
	db, _ := testdb.New(t)
	ctx := context.Background()
	if err := storage.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	b, _ := setupBot(t, db)
	defer b.cancel()
	if err := b.db.SetLog(ctx, "10", "messageaction", "20"); err != nil {
		t.Fatal(err)
	}
	if err := b.cfg.SetLanguage("10", "zh_TW"); err != nil {
		t.Fatal(err)
	}
	user := &dg.User{ID: "3", Username: "tester"}
	message := &dg.Message{ID: "50", GuildID: "10", ChannelID: "30", Author: user, Content: "before"}
	b.logs.remember(message)
	b.logEvent(&dg.MessageUpdate{Message: &dg.Message{ID: "50", Content: "after"}})
	attachment := &dg.MessageAttachment{Filename: "notes.txt", URL: "https://cdn.example/1"}
	b.logEvent(&dg.MessageUpdate{Message: &dg.Message{ID: "50", Attachments: []*dg.MessageAttachment{attachment}}})
	b.logEvent(&dg.MessageDelete{Message: &dg.Message{ID: "50"}})

	botUser := &dg.User{ID: "900", Bot: true}
	b.gateway(nil, &dg.MessageCreate{Message: &dg.Message{ID: "51", GuildID: "10", ChannelID: "30", Author: botUser, Content: "internal"}})
	b.logEvent(&dg.MessageUpdate{Message: &dg.Message{ID: "51", Content: "internal edit"}})
	b.logEvent(&dg.MessageDelete{Message: &dg.Message{ID: "51"}})
	var ids []string
	for i := range 21 {
		id := fmt.Sprint(100 + i)
		content := fmt.Sprintf("sample-%02d ", i) + strings.Repeat("字", 210)
		if i == 0 {
			content = ""
		}
		b.gateway(nil, &dg.MessageCreate{Message: &dg.Message{ID: id, GuildID: "10", ChannelID: "30", Author: botUser, Content: content}})
		ids = append(ids, id)
	}
	ids = append(ids, "uncached")
	b.logEvent(&dg.MessageDeleteBulk{GuildID: "10", ChannelID: "30", Messages: ids})
	b.wg.Wait()

	fields := map[string]map[string]string{}
	if got := len(b.logs.batches["20"]); got != 3 {
		t.Fatalf("expected edit, deletion and bulk deletion audit entries, got %d", got)
	}
	for _, e := range b.logs.batches["20"] {
		if embedSize(e) > 6000 {
			t.Fatal("oversized audit embed")
		}
		fields[e.Title] = map[string]string{}
		for _, f := range e.Fields {
			if len([]rune(f.Value)) > 1024 {
				t.Fatal("oversized audit field", f.Name)
			}
			fields[e.Title][f.Name] += f.Value + "\n"
		}
	}
	value := func(title, field string) string {
		return strings.TrimSuffix(fields[b.cat.t("zh_TW", title)][b.cat.t("zh_TW", field)], "\n")
	}
	if got := value("message_edited_title", "jump_to_message"); got != "https://discord.com/channels/10/30/50" {
		t.Fatal("jump link", got)
	}
	if got := value("message_deleted_title", "attachments"); got != "notes.txt (https://cdn.example/1)" {
		t.Fatal("attachments", got)
	}
	if value("message_deleted_title", "original_message") != "after" || value("bulk_delete_title", "bulk_delete_count") != "22" {
		t.Fatal("cached content or bulk count lost")
	}
	samples := value("bulk_delete_title", "bulk_delete_messages")
	for i := 1; i < 20; i++ {
		if !strings.Contains(samples, fmt.Sprintf("sample-%02d ", i)) {
			t.Fatalf("missing preview %d", i)
		}
	}
	prefix := "sample-01 "
	if !strings.Contains(samples, prefix+strings.Repeat("字", 200-len(prefix)-1)+"…") {
		t.Fatal("bulk preview did not retain 200 characters")
	}
	if strings.Contains(samples, "sample-20 ") || !strings.Contains(samples, b.cat.t("zh_TW", "bulk_delete_more", "count", "2")) || !strings.Contains(samples, b.cat.t("zh_TW", "no_text_content")) || len(b.logs.messages) != 0 {
		t.Fatal("incorrect bulk preview, remainder or cache cleanup")
	}
}

func TestMemberLogUsesPostEventGuildTotal(t *testing.T) {
	b, _ := setupBot(t, nil)
	defer b.cancel()
	guild := addGuild(t, b)
	guild.MemberCount = 80 // Only seven member records are cached.
	member := &dg.Member{GuildID: guild.ID, User: &dg.User{ID: "123"}}
	for _, tc := range []struct {
		event any
		want  [2]string
	}{
		{&dg.GuildMemberAdd{Member: member}, [2]string{"member_join_count", "81"}},
		{&dg.GuildMemberRemove{Member: member}, [2]string{"member_leave_count", "80"}},
	} {
		if err := b.S.State.OnInterface(b.S, tc.event); err != nil {
			t.Fatal(err)
		}
		if record := b.memberRecord(tc.event); !slices.Contains(record.fields, tc.want) {
			t.Fatal(record.fields)
		}
	}
}

func TestCommandLifecycleLogs(t *testing.T) {
	var out bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&out, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	b, f := setupBot(t, nil)
	defer b.cancel()
	user := &dg.User{ID: "6", Username: "tester"}
	b.prefix(&dg.Message{Author: user, ChannelID: "20", Content: "!!help private-argument"})
	slash := interaction("update", "6")
	slash.User = user
	b.interaction(slash)
	f.answer = func(call) (int, string) { return http.StatusForbidden, "{}" }
	b.prefix(&dg.Message{Author: user, ChannelID: "20", Content: "!!help"})
	if strings.Contains(out.String(), "private-argument") || strings.Contains(out.String(), slash.Token) {
		t.Fatal("command argument or interaction token in operational logs")
	}
	var stages []string
	for _, line := range bytes.Split(bytes.TrimSpace(out.Bytes()), []byte("\n")) {
		var entry struct {
			Level, Msg, Command, User, Guild, Reference string
			UserID                                      string `json:"user_id"`
		}
		if err := json.Unmarshal(line, &entry); err != nil {
			t.Fatal(err)
		}
		if entry.Command == "" { // Transport failure while replying to the failed command.
			continue
		}
		if entry.User != "tester" || entry.UserID != "6" || entry.Guild != "DM" || (entry.Msg == "command failed" && entry.Reference == "") {
			t.Fatal(entry)
		}
		stages = append(stages, entry.Command+" "+entry.Level+" "+entry.Msg)
	}
	want := []string{"help INFO command requested", "help INFO executing command", "help INFO command completed",
		"update INFO command requested", "update WARN command permission denied",
		"help INFO command requested", "help INFO executing command", "help ERROR command failed"}
	if !slices.Equal(stages, want) {
		t.Fatal(stages)
	}
}
