package r6

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/fileutil"
)

type List []string

func (l *List) UnmarshalJSON(data []byte) error {
	var a []string
	if err := json.Unmarshal(data, &a); err == nil {
		*l = a
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s != "" {
		*l = List{s}
	}
	return nil
}

type Map struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Location    string `json:"location"`
	Released    string `json:"released"`
	Playlists   List   `json:"playlists"`
	Reworked    string `json:"reworked"`
	Description string `json:"description"`
	Blueprint   string `json:"blueprint_zip"`
	Floors      List   `json:"floors"`
}

type Loadout struct {
	Primary   List `json:"primary"`
	Secondary List `json:"secondary"`
	Gadget    List `json:"gadget"`
}

type Operator struct {
	Name   string  `json:"name"`
	Icon   string  `json:"icon"`
	Weapon Loadout `json:"weapon"`
}

type Maps map[string]Map
type Operators map[string]map[string]Operator

func (d Maps) validate() error {
	hasPool := false
	for k, m := range d {
		if strings.TrimSpace(m.Name) == "" || (len(m.Playlists) == 0 && m.Released == "" && m.Location == "") {
			return fmt.Errorf("incomplete map %q", k)
		}
		if len(m.Playlists) > 0 {
			hasPool = true
		}
	}
	if !hasPool {
		return errors.New("no map playlists found")
	}
	return nil
}

func (d Operators) validate() error {
	for _, side := range []string{"Att", "Def"} {
		if len(d[side]) == 0 {
			return fmt.Errorf("missing operator roster %s", side)
		}
		for k, o := range d[side] {
			if strings.TrimSpace(o.Name) == "" || len(o.Weapon.Primary) == 0 || slices.ContainsFunc(o.Weapon.Primary, func(p string) bool { return strings.TrimSpace(p) == "" }) {
				return fmt.Errorf("incomplete operator %q", k)
			}
		}
	}
	return nil
}

type Catalog struct {
	dir    string
	mu     sync.RWMutex
	update sync.Mutex
	maps   Maps
	ops    Operators
	client *http.Client
	base   string
}

func Open(dir string) (*Catalog, error) {
	c := &Catalog{dir: dir, client: &http.Client{Timeout: 30 * time.Second}, base: "https://www.ubisoft.com/en-gb/game/rainbow-six/siege/game-info/"}
	var err error
	c.maps, err = readDataset[Maps](dir, "maplist.json")
	if err != nil {
		return nil, err
	}
	c.ops, err = readDataset[Operators](dir, "operatorlist.json")
	if err != nil {
		return nil, err
	}
	return c, nil
}

func readDataset[T interface{ validate() error }](dir, name string) (T, error) {
	var zero T
	for _, sub := range []string{"runtime", ""} {
		path := filepath.Join(dir, sub, name)
		data, err := os.ReadFile(path)
		var value T
		if err == nil {
			err = json.Unmarshal(data, &value)
		}
		if err == nil {
			err = value.validate()
		}
		if err == nil {
			return value, nil
		}
		if sub == "" {
			return zero, fmt.Errorf("%s: %w", path, err)
		}
		if !os.IsNotExist(err) {
			slog.Warn("invalid R6 runtime data, using bundled file", "file", path, "error", err)
		}
	}
	return zero, os.ErrNotExist
}

// Snapshots are immutable. A refresh swaps a complete validated dataset.
func (c *Catalog) Snapshot() (Maps, Operators) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.maps, c.ops
}

func (c *Catalog) Refresh(ctx context.Context, kind string) (int, error) {
	c.update.Lock()
	defer c.update.Unlock()
	dir := filepath.Join(c.dir, "runtime")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return 0, err
	}
	switch kind {
	case "maps":
		maps, err := c.scrapeMaps(ctx)
		if err != nil {
			return 0, err
		}
		if err = maps.validate(); err != nil {
			return 0, err
		}
		if err = fileutil.WriteJSON(filepath.Join(dir, "maplist.json"), maps, 0644); err != nil {
			return 0, err
		}
		c.mu.Lock()
		c.maps = maps
		c.mu.Unlock()
		return len(maps), nil
	case "operators":
		ops, err := c.scrapeOperators(ctx)
		if err != nil {
			return 0, err
		}
		if err = ops.validate(); err != nil {
			return 0, err
		}
		if err = fileutil.WriteJSON(filepath.Join(dir, "operatorlist.json"), ops, 0644); err != nil {
			return 0, err
		}
		c.mu.Lock()
		c.ops = ops
		c.mu.Unlock()
		return len(ops["Att"]) + len(ops["Def"]), nil
	}
	return 0, fmt.Errorf("unknown R6 dataset %q", kind)
}
