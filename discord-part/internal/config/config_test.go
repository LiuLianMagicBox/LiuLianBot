package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestLegacyIDsConcurrentEditsAndExternalReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	original := `{"bot_owner":[9007199254740993],"custom":{"id":9007199254740995},"bot_admin":["2"],"guild_admins":{"3":[4]}}`
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := s.Current()
	if !c.Owner("9007199254740993") || !c.GuildAdmin("3", "4") || !c.Admin("2") || c.Prefix != ">" {
		t.Fatal(c)
	}
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.SetAdmin("", fmt.Sprint(100+i), true); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if err = s.SetLanguage("3", "zh_TW"); err != nil {
		t.Fatal(err)
	}
	c, err = s.Current()
	if err != nil || len(c.Admins) != 17 || c.Language("3") != "zh_TW" {
		t.Fatal(c, err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "9007199254740995") {
		t.Fatal("lost precision in an unknown key")
	}
	tmp := path + ".new"
	if err = os.WriteFile(tmp, []byte(`{"prefix":"!","default_language":"en"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
	c, err = s.Current()
	if err != nil || c.Prefix != "!" || c.Admin("2") {
		t.Fatal("stale configuration", err)
	}
}
