package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/testdb"
)

func execSQL(t *testing.T, db *sql.DB, stmt string, args ...any) {
	t.Helper()
	if _, err := db.Exec(stmt, args...); err != nil {
		t.Fatal(err)
	}
}

func TestFreshAndLegacyMigrations(t *testing.T) {
	db, cfg := testdb.New(t)
	ctx := context.Background()
	execSQL(t, db, "CREATE TABLE private_voice_channels (id INT AUTO_INCREMENT PRIMARY KEY,guild_id BIGINT,channel_id BIGINT,owner_id BIGINT,config_json JSON,created_at DATETIME DEFAULT CURRENT_TIMESTAMP,updated_at DATETIME DEFAULT CURRENT_TIMESTAMP)")
	execSQL(t, db, `INSERT INTO private_voice_channels(guild_id,channel_id,owner_id,config_json) VALUES(1,10,3,'{"type":"trigger"}'),(1,11,3,'{"type":"trigger"}'),(1,12,4,'{"type":"private"}'),(1,12,5,'{"type":"private"}')`)
	host, portStr, _ := net.SplitHostPort(cfg.Addr)
	port, _ := strconv.Atoi(portStr)
	for _, key := range []string{"mysql", "mysql_config"} {
		f := filepath.Join(t.TempDir(), "config.json")
		raw, _ := json.Marshal(map[string]any{key: map[string]any{"host": host, "port": port, "user": cfg.User, "password": cfg.Passwd, "database": cfg.DBName}})
		if err := os.WriteFile(f, raw, 0600); err != nil {
			t.Fatal(err)
		}
		s, err := Open(ctx, f)
		if err != nil {
			t.Fatal(err)
		}
		s.Close()
	}
	s := &Store{db}
	v, err := s.PrivateChannels(ctx, "")
	if err != nil || len(v) != 1 || v[0].Owner != "5" {
		t.Fatalf("private %+v, %v", v, err)
	}
	ch, err := s.Trigger(ctx, "1")
	if ch != "11" || err != nil {
		t.Fatal(ch, err)
	}
	var n int
	if err = db.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&n); err != nil || n != 12 {
		t.Fatal(n, err)
	}
	if err = s.SetTrigger(ctx, "1", "21", "3"); err != nil {
		t.Fatal(err)
	}
	if err = s.SetTrigger(ctx, "1", "", "3"); err != nil {
		t.Fatal(err)
	}
	if err = s.SetLog(ctx, "1", "voiceaction", "30"); err != nil {
		t.Fatal(err)
	}
	if err = s.SetLog(ctx, "1", "all", "31"); err != nil {
		t.Fatal(err)
	}
	logs, err := s.Logs(ctx, "1")
	if err != nil || len(logs) != 1 || logs["all"] != "31" {
		t.Fatal(logs, err)
	}
	execSQL(t, db, "DELETE FROM website_schema_migrations")
	if Migrate(ctx, db) == nil {
		t.Fatal("missing companion migration accepted")
	}
}

func TestConcurrentRegistrationAndDelivery(t *testing.T) {
	db, _ := testdb.New(t)
	s := &Store{db}
	ctx := context.Background()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	for n := 1; n <= 4; n++ {
		execSQL(t, db, "INSERT INTO website_users(id,username,discord_user_id) VALUES(?,?,?)", n, fmt.Sprint(n), 100+n)
	}
	execSQL(t, db, "INSERT INTO website_events(id,created_by,guild_id,title,start_at,max_players) VALUES(1,'1',99,'Match',UTC_TIMESTAMP()+INTERVAL 1 DAY,1)")
	var wg sync.WaitGroup
	for n := 1; n <= 4; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Register(ctx, "99", fmt.Sprint(100+n), 1, true); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	var seated, first string
	if err := db.QueryRow("SELECT u.discord_user_id FROM website_event_participants p JOIN website_users u ON p.user_id=u.id").Scan(&seated); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT u.discord_user_id FROM website_event_waitlist w JOIN website_users u ON w.user_id=u.id ORDER BY ticket LIMIT 1").Scan(&first); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ g, u, status string }{{"98", seated, "not_found"}, {"99", "999", "not_linked"}, {"99", first, "waitlisted"}, {"99", seated, "already_joined"}} {
		v, err := s.Register(ctx, tc.g, tc.u, 1, true)
		if err != nil || v.Status != tc.status {
			t.Fatal(v, err)
		}
	}
	list, err := s.Events(ctx, "99", first, 1)
	if err != nil || len(list) != 1 || list[0].Joined != 1 || list[0].Waiting != 3 || list[0].Position != 1 {
		t.Fatal(list, err)
	}
	if v, err := s.Register(ctx, "99", seated, 1, false); err != nil || v.Status != "left" {
		t.Fatal(v, err)
	}
	list, err = s.Events(ctx, "99", first, 1)
	if err != nil || len(list) != 1 || list[0].Seat != 2 {
		t.Fatal(list, err)
	}
	one, err := s.Claim(ctx)
	if err != nil || one == nil || one.Recipient != first {
		t.Fatal(one, err)
	}
	if again, err := s.Claim(ctx); err != nil || again != nil {
		t.Fatal(again, err)
	}
	execSQL(t, db, "UPDATE website_announcements SET claimed_at=UTC_TIMESTAMP()-INTERVAL 20 MINUTE")
	if err = s.Recover(ctx); err != nil {
		t.Fatal(err)
	}
	if err = s.Finish(ctx, one, "sent", "9007199254740993"); err != nil {
		t.Fatal(err)
	}
	var status, id string
	if err = db.QueryRow("SELECT status,discord_message_id FROM website_announcements WHERE id=?", one.ID).Scan(&status, &id); err != nil || status != "sent" || id != "9007199254740993" {
		t.Fatal(status, id, err)
	}
	execSQL(t, db, "UPDATE website_events SET visible=0")
	if _, found, err := s.Participants(ctx, "99", 1); found || err != nil {
		t.Fatal(found, err)
	}
	execSQL(t, db, "INSERT INTO website_link_codes(user_id,code_hash,expires_at) VALUES('1',?,UTC_TIMESTAMP()+INTERVAL 1 HOUR)", fmt.Sprintf("%x", sha256.Sum256([]byte("ABC01234"))))
	for _, expect := range []string{"linked", "invalid"} {
		v, err := s.Link(ctx, "abc01234", "987")
		if err != nil || v != expect {
			t.Fatal(v, err)
		}
	}
}
