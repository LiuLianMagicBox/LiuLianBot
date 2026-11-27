package bot

import (
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/r6"
	dg "github.com/bwmarrin/discordgo"
)

func pick(items []string) string {
	if len(items) == 0 {
		return "N/A"
	}
	return items[rand.IntN(len(items))]
}

func normalizeSide(s string) string {
	switch strings.ToLower(s) {
	case "att", "atk", "attack", "attacker":
		return "Att"
	case "def", "defender", "defense", "defence":
		return "Def"
	case "map":
		return "Map"
	}
	return ""
}

func (b *Bot) rollText(lang, choice string, accessories bool) string {
	data, ops := b.r6.Snapshot()
	tr := func(key string) string { return b.cat.t(lang, key) }
	if choice == "Map" {
		m := data[pick(slices.Collect(maps.Keys(data)))]
		mode := pick([]string{"Bomb", "Secure Area", "Hostage"})
		return fmt.Sprintf("🗺️ %s: %s\n%s: %s", tr("r6_map_name"), m.Name, tr("r6_map_game_modes"), mode)
	}
	var candidates []r6.Operator
	for side, roster := range ops {
		if choice == "" || side == choice {
			candidates = append(candidates, slices.Collect(maps.Values(roster))...)
		}
	}
	if len(candidates) == 0 {
		return tr("r6_no_operator_found")
	}
	op := candidates[rand.IntN(len(candidates))]
	side := tr("r6_defense")
	if _, ok := ops["Att"][op.Name]; ok {
		side = tr("r6_attack")
	}
	result := fmt.Sprintf("🎲 %s · %s\n%s: %s\n%s: %s\n%s: %s", side, op.Name, tr("r6_Primary_Weapon"), pick(op.Weapon.Primary), tr("r6_Secondary_Weapon"), pick(op.Weapon.Secondary), tr("r6_Gadget"), pick(op.Weapon.Gadget))
	if accessories {
		pieces := []string{pick([]string{"r6_1xScope", "r6_AcogOrHighScope"}), pick([]string{"r6_compensator", "r6_flashHider", "r6_extendedBarrel", "r6_suppressor", "r6_muzzleBrake"}), pick([]string{"r6_verticalGrip", "r6_angledGrip", "r6_horizontalGrip"}), "r6_laserSight"}
		for i, k := range pieces {
			pieces[i] = tr(k)
		}
		result += "\n" + tr("r6_Accessories") + ": " + strings.Join(pieces, ", ")
	}
	return result
}

func r6Command(r *request) error {
	switch r.name {
	case "r6maproll":
		return r.say(r.rollText(r.lang, "Map", false))
	case "r6opsroll":
		side := strings.ToLower(r.arg("side"))
		switch {
		case strings.HasPrefix(side, "att"), side == "atk":
			side = "Att"
		case strings.HasPrefix(side, "def"):
			side = "Def"
		default:
			side = ""
		}
		return r.say(r.rollText(r.lang, side, false))
	}
	query := strings.ToLower(r.arg("map_name"))
	if query == "" {
		return r.say(r.cfgNow.Prefix + "getr6mapinfo <map name>")
	}
	data, _ := r.r6.Snapshot()
	var best r6.Map
	rank := 0
	for _, key := range slices.Sorted(maps.Keys(data)) {
		m := data[key]
		name := strings.ToLower(m.Name)
		score := 0
		switch {
		case name == query:
			score = 3
		case strings.HasPrefix(name, query):
			score = 2
		case strings.Contains(name, query):
			score = 1
		}
		if score > rank {
			rank = score
			best = m
		}
	}
	if rank == 0 {
		return r.say(r.bi("No matching map.", "找不到相符地圖。"))
	}
	lines := []string{"🗺️ " + best.Name, r.t("r6_map_location") + " · " + best.Location}
	if len(best.Playlists) > 0 {
		lines = append(lines, r.bi("Playlists", "模式清單")+" · "+strings.Join(best.Playlists, ", "))
	}
	if best.Released != "" {
		lines = append(lines, r.bi("Released", "推出日期")+" · "+best.Released)
	}
	if best.URL != "" {
		lines = append(lines, best.URL)
	}
	return r.say(strings.Join(lines, "\n"))
}

func refreshR6(r *request) error {
	if err := r.progress(r.bi("Updating Rainbow Six data…", "正在更新《彩虹六號》資料…")); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(r.ctx, 12*time.Minute)
	defer cancel()
	var lines []string
	for _, kind := range []string{"maps", "operators"} {
		n, err := r.r6.Refresh(ctx, kind)
		if err != nil {
			report("refresh R6 "+kind, err)
			lines = append(lines, kind+" · "+r.bi("failed, previous data retained", "更新失敗，已保留原有資料"))
		} else {
			lines = append(lines, kind+" · "+strconv.Itoa(n))
		}
	}
	return r.say(strings.Join(lines, "\n"))
}

func roller(r *request) error {
	channel, dm := "", false
	var err error
	if r.gid != "" {
		channel, dm, err = r.db.RollChannel(r.ctx, r.gid)
		if err != nil {
			return err
		}
		if channel != "" && channel != r.cid {
			return r.say(r.t("roller_wrong_channel", "channel", "<#"+channel+">"))
		}
	}
	if choice := normalizeSide(r.arg("target")); choice != "" {
		text := r.rollText(r.lang, choice, true)
		if !dm {
			return r.say(text)
		}
		return r.say(r.sendRollDM(r.user.ID, r.lang, text))
	}
	return r.panel(&panel{kind: "roll", dm: dm}, r.cid)
}

func (b *Bot) sendRollDM(user, lang, text string) string {
	target, err := b.S.UserChannelCreate(user, dg.WithContext(b.ctx))
	if err == nil {
		_, err = b.S.ChannelMessageSend(target.ID, text, dg.WithContext(b.ctx))
	}
	if err != nil {
		return b.cat.t(lang, "roller_dm_failed")
	}
	return b.cat.t(lang, "roller_dm_sent")
}

func rollerSettings(r *request) error {
	mode := strings.ToLower(r.arg("mode"))
	dm := true
	switch mode {
	case "", "dm", "d", "private":
	case "channel", "ch", "public":
		dm = false
	default:
		return r.say(r.t("setrollermode_invalid", "mode", mode))
	}
	if r.name == "setrollermode" {
		if mode == "" {
			return r.say(r.t("setrollermode_usage", "prefix", r.cfgNow.Prefix))
		}
		ch, _, err := r.db.RollChannel(r.ctx, r.gid)
		if err != nil {
			return err
		}
		if ch == "" {
			return r.say(r.t("setrollermode_no_channel"))
		}
		if _, err = r.db.ExecContext(r.ctx, "UPDATE guild_roller_channels SET dm_result=? WHERE guild_id=?", dm, r.gid); err != nil {
			return err
		}
		return r.say(r.t("setrollermode_success", "mode", mode))
	}
	ch := r.targetChannel(snow(r.arg("channel")))
	if !textChannel(ch) {
		return r.say(r.t("setrollerchannel_not_text"))
	}
	if err := r.db.SetRollChannel(r.ctx, r.gid, ch.ID, dm); err != nil {
		return err
	}
	report("post roller prompt", r.panel(&panel{kind: "roll", dm: dm}, ch.ID))
	return r.say(r.t("setrollerchannel_success", "channel", ch.Mention()))
}

func veto(r *request) error {
	ids := []string{snow(r.arg("captain_a")), snow(r.arg("captain_b"))}
	playlist := r.arg("playlist")
	if ids[0] == "" || ids[1] == "" || ids[0] == ids[1] {
		return r.say(r.bi("Choose two different captains.", "請選擇兩名不同的隊長。"))
	}
	for _, id := range ids {
		m, err := r.member(r.gid, id)
		if err != nil || m.User == nil || m.User.Bot {
			return r.say(r.bi("Both captains must be members of this server.", "兩位隊長必須是此伺服器的成員。"))
		}
	}
	data, _ := r.r6.Snapshot()
	unique := map[string]bool{}
	for _, m := range data {
		if slices.ContainsFunc(m.Playlists, func(p string) bool { return strings.EqualFold(p, playlist) }) {
			name, _, _ := strings.Cut(m.Name, "|")
			unique[strings.TrimSpace(name)] = true
		}
	}
	pool := slices.Collect(maps.Keys(unique))
	if len(pool) < 5 {
		return r.say(r.bi("This playlist needs at least five maps.", "此模式需要至少五張地圖。"))
	}
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	return r.panel(&panel{kind: "veto", captains: ids, maps: pool[:5], playlist: playlist}, r.cid)
}
