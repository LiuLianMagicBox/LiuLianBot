package bot

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	assets "github.com/LiuLianMagicBox/LiuLianBot/discord-part"
	"github.com/bwmarrin/discordgo"
)

type option struct {
	Name, Type, Description string
	EnglishDescription      string `json:"description_en"`
	Required                bool
	Choices                 []string
}

type spec struct {
	Name    string `json:"command"`
	Group   string `json:"command_type"`
	Options []option
}

type catalog struct {
	list    []spec
	byName  map[string]spec
	locales map[string]map[string]string
}

func loadCatalog() (catalog, error) {
	c := catalog{byName: map[string]spec{}, locales: map[string]map[string]string{}}
	data, err := assets.Files.ReadFile("tools/interaction_args.json")
	if err != nil {
		return c, err
	}
	if err = json.Unmarshal(data, &c.list); err != nil {
		return c, err
	}
	for _, s := range c.list {
		if _, ok := c.byName[s.Name]; ok {
			return c, fmt.Errorf("duplicate command %s", s.Name)
		}
		if handlers[s.Name] == nil {
			return c, fmt.Errorf("missing handler for %s", s.Name)
		}
		c.byName[s.Name] = s
	}
	if len(c.list) != len(handlers) {
		return c, fmt.Errorf("command registry and option catalogue differ")
	}
	for _, lang := range []string{"en", "zh_TW"} {
		data, err = assets.Files.ReadFile("locales/" + lang + ".json")
		if err != nil {
			return c, err
		}
		var entries map[string]json.RawMessage
		if err = json.Unmarshal(data, &entries); err != nil {
			return c, err
		}
		table := map[string]string{}
		for key, raw := range entries {
			var value string
			if err = json.Unmarshal(raw, &value); err != nil {
				var lines []string
				if err = json.Unmarshal(raw, &lines); err != nil {
					return c, fmt.Errorf("locale %s key %s: %w", lang, key, err)
				}
				value = strings.Join(lines, "\n")
			}
			table[key] = value
		}
		c.locales[lang] = table
	}
	return c, nil
}

func (c catalog) t(lang, key string, args ...string) string {
	s := c.locales[lang][key]
	if s == "" {
		s = c.locales["en"][key]
	}
	if s == "" {
		s = key
	}
	for i := 0; i+1 < len(args); i += 2 {
		s = strings.ReplaceAll(s, "{"+args[i]+"}", args[i+1])
	}
	return s
}

func (c catalog) desc(lang, cmd string) string {
	s := c.t(lang, "cmd_desc_"+cmd)
	if strings.HasPrefix(s, "cmd_desc_") {
		return strings.ReplaceAll(cmd, "_", " ")
	}
	return s
}

func (c catalog) commands(lang string) []*discordgo.ApplicationCommand {
	types := map[string]discordgo.ApplicationCommandOptionType{
		"str":           discordgo.ApplicationCommandOptionString,
		"int":           discordgo.ApplicationCommandOptionInteger,
		"role":          discordgo.ApplicationCommandOptionRole,
		"user":          discordgo.ApplicationCommandOptionUser,
		"voice_channel": discordgo.ApplicationCommandOptionChannel,
		"text_channel":  discordgo.ApplicationCommandOptionChannel,
	}
	var result []*discordgo.ApplicationCommand
	for _, s := range c.list {
		english, chinese := clip(c.desc("en", s.Name), 100), clip(c.desc("zh_TW", s.Name), 100)
		cmd := &discordgo.ApplicationCommand{
			Name: s.Name, Description: clip(c.desc(lang, s.Name), 100),
			DescriptionLocalizations: &map[discordgo.Locale]string{
				discordgo.EnglishUS: english, discordgo.EnglishGB: english, discordgo.ChineseTW: chinese,
			},
		}
		for _, v := range s.Options {
			o := &discordgo.ApplicationCommandOption{
				Name: v.Name, Description: v.EnglishDescription, Required: v.Required, Type: types[v.Type],
				DescriptionLocalizations: map[discordgo.Locale]string{discordgo.EnglishUS: v.EnglishDescription, discordgo.EnglishGB: v.EnglishDescription, discordgo.ChineseTW: v.Description},
			}
			if lang == "zh_TW" {
				o.Description = v.Description
			}
			switch v.Type {
			case "voice_channel":
				o.ChannelTypes = []discordgo.ChannelType{discordgo.ChannelTypeGuildVoice}
			case "text_channel":
				o.ChannelTypes = []discordgo.ChannelType{discordgo.ChannelTypeGuildText, discordgo.ChannelTypeGuildNews}
			}
			for _, value := range v.Choices {
				o.Choices = append(o.Choices, &discordgo.ApplicationCommandOptionChoice{Name: value, Value: value})
			}
			cmd.Options = append(cmd.Options, o)
		}
		result = append(result, cmd)
	}
	return result
}

func (c catalog) names(group string) []string {
	var out []string
	for _, s := range c.list {
		if s.Group == group {
			out = append(out, s.Name)
		}
	}
	sort.Strings(out)
	return out
}

func clip(s string, n int) string {
	v := []rune(s)
	if len(v) > n {
		return string(v[:n-1]) + "…"
	}
	return s
}
