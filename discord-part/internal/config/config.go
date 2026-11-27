package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/fileutil"
)

// ID accepts the numeric and quoted snowflakes used by existing installations.
type ID string

func (id *ID) UnmarshalJSON(raw []byte) error {
	s := string(raw)
	if len(raw) > 0 && raw[0] == '"' {
		if err := json.Unmarshal(raw, &s); err != nil {
			return err
		}
	}
	if _, err := strconv.ParseUint(s, 10, 64); err != nil {
		return fmt.Errorf("invalid Discord ID")
	}
	*id = ID(s)
	return nil
}

type Updater struct {
	Repo        string `json:"github_repo"`
	Token       string `json:"github_token"`
	Branch      string `json:"branch"`
	AutoRestart bool   `json:"auto_restart"`
}

type Config struct {
	Token           string                           `json:"token"`
	Prefix          string                           `json:"prefix"`
	Owners          []ID                             `json:"bot_owner"`
	Admins          []ID                             `json:"bot_admin"`
	GuildAdmins     map[string][]ID                  `json:"guild_admins"`
	GuildLanguages  map[string]string                `json:"guild_languages"`
	DefaultLanguage string                           `json:"default_language"`
	LoggingLevel    string                           `json:"logging_level"`
	Activity        struct{ Type, Name, URL string } `json:"activity"`
	Updater         Updater                          `json:"updater"`
}

func (c Config) Language(guild string) string {
	if v := c.GuildLanguages[guild]; v != "" {
		return v
	}
	return c.DefaultLanguage
}

func (c Config) Owner(user string) bool { return slices.Contains(c.Owners, ID(user)) }
func (c Config) Admin(user string) bool { return slices.Contains(c.Admins, ID(user)) }
func (c Config) GuildAdmin(guild, user string) bool {
	return slices.Contains(c.GuildAdmins[guild], ID(user))
}

type Store struct {
	path     string
	mu       sync.Mutex
	cached   Config
	raw      []byte
	fileInfo os.FileInfo
}

func Open(path string) (*Store, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	s := &Store{path: resolved}
	_, err = s.Current()
	return s, err
}

func (s *Store) Current() (Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.read()
	if err != nil {
		return Config{}, err
	}
	c.Owners = slices.Clone(c.Owners)
	c.Admins = slices.Clone(c.Admins)
	c.GuildLanguages = maps.Clone(c.GuildLanguages)
	c.GuildAdmins = maps.Clone(c.GuildAdmins)
	for k, ids := range c.GuildAdmins {
		c.GuildAdmins[k] = slices.Clone(ids)
	}
	return c, nil
}

// Always observe atomic replacements made by the companion website.
func (s *Store) read() (Config, error) {
	info, err := os.Stat(s.path)
	if err != nil {
		return Config{}, err
	}
	if s.fileInfo != nil && os.SameFile(info, s.fileInfo) && info.ModTime() == s.fileInfo.ModTime() && info.Size() == s.fileInfo.Size() {
		return s.cached, nil
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		return Config{}, err
	}
	if bytes.Equal(data, s.raw) {
		s.fileInfo = info
		return s.cached, nil
	}
	c := Config{Prefix: ">", DefaultLanguage: "en", LoggingLevel: "WARNING"}
	if len(bytes.TrimSpace(data)) == 0 || bytes.TrimSpace(data)[0] != '{' {
		return Config{}, errors.New("invalid bot configuration")
	}
	if err = json.Unmarshal(data, &c); err != nil {
		return Config{}, err
	}
	if c.Prefix == "" {
		return Config{}, errors.New("command prefix is empty")
	}
	if c.Updater.Branch == "" {
		c.Updater.Branch = "master"
	}
	s.fileInfo = info
	s.raw = data
	s.cached = c
	return c, nil
}

func (s *Store) edit(change func(Config, map[string]any) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.read()
	if err != nil {
		return err
	}
	var doc map[string]any
	d := json.NewDecoder(bytes.NewReader(s.raw))
	d.UseNumber()
	if err = d.Decode(&doc); err != nil {
		return err
	}
	if err = change(c, doc); err != nil {
		return err
	}
	info, err := os.Stat(s.path)
	if err != nil {
		return err
	}
	current, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, s.raw) {
		return errors.New("configuration changed concurrently, retry")
	}
	return fileutil.WriteJSON(s.path, doc, info.Mode().Perm())
}

func (s *Store) SetLanguage(guild, lang string) error {
	return s.edit(func(c Config, doc map[string]any) error {
		langs := map[string]string{}
		for k, v := range c.GuildLanguages {
			langs[k] = v
		}
		langs[guild] = lang
		doc["guild_languages"] = langs
		return nil
	})
}

func (s *Store) SetAdmin(guild, user string, add bool) (bool, error) {
	changed := false
	err := s.edit(func(c Config, doc map[string]any) error {
		ids := c.Admins
		if guild != "" {
			ids = c.GuildAdmins[guild]
		}
		found := slices.Contains(ids, ID(user))
		if found == add {
			return nil
		}
		changed = true
		ids = slices.Clone(ids)
		if add {
			ids = append(ids, ID(user))
		} else {
			ids = slices.DeleteFunc(ids, func(v ID) bool { return v == ID(user) })
		}
		if guild == "" {
			doc["bot_admin"] = ids
		} else {
			byGuild := map[string][]ID{}
			for k, v := range c.GuildAdmins {
				byGuild[k] = v
			}
			byGuild[guild] = ids
			doc["guild_admins"] = byGuild
		}
		return nil
	})
	return changed, err
}
