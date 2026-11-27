package r6

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRefreshKeepsSeedAndLastValidDataset(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"maplist.json", "operatorlist.json"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", "shared", "r6", name))
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, name), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(dir, "maplist.json"))
	fail := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/game-info/maps":
			fmt.Fprint(w, `<a href="/game-info/maps/example">Map</a>`)
		case "/game-info/maps/example":
			if fail {
				fmt.Fprint(w, "<h1>Broken</h1>")
				return
			}
			fmt.Fprint(w, `<h2 class="map-details__info__title">Example</h2><div><span>Location<!-- -->: </span>HK</div><div><span>Playlists<!-- -->: </span>Quick Match, Ranked</div>`)
		case "/game-info/operators":
			for _, side := range []string{"Attacker", "Defender"} {
				if fail && side == "Defender" {
					continue
				}
				fmt.Fprintf(w, `<article data-testid="operator-card"><h3>%s</h3><span data-testid="operator-role">%s</span><p data-testid="weapon-primary">Test item</p></article>`, side, side)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	c.base = server.URL + "/game-info/"
	for _, kind := range []string{"maps", "operators"} {
		if _, err = c.Refresh(context.Background(), kind); err != nil {
			t.Fatal(err)
		}
	}
	m, o := c.Snapshot()
	if v := m["Example"]; v.Location != "HK" || strings.Join(v.Playlists, ",") != "Quick Match,Ranked" || len(o["Def"]) != 1 {
		t.Fatal(m, o)
	}
	fail = true
	for _, kind := range []string{"maps", "operators"} {
		if _, err = c.Refresh(context.Background(), kind); err == nil {
			t.Fatal("accepted incomplete", kind)
		}
	}
	seed, _ := os.ReadFile(filepath.Join(dir, "maplist.json"))
	if string(seed) != string(before) {
		t.Fatal("modified tracked seed")
	}
	loaded, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	m, o = loaded.Snapshot()
	if len(m) != 1 || len(o["Att"]) != 1 {
		t.Fatal("lost runtime data")
	}
	if err = os.WriteFile(filepath.Join(dir, "runtime", "maplist.json"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	m, o = loaded.Snapshot()
	if len(m) <= 1 || len(o["Def"]) != 1 {
		t.Fatal("independent fallback failed")
	}
}

func TestLegacyScalarPlaylist(t *testing.T) {
	var m Map
	if err := json.Unmarshal([]byte(`{"name":"Legacy","playlists":"Ranked"}`), &m); err != nil || len(m.Playlists) != 1 {
		t.Fatal(m, err)
	}
}
