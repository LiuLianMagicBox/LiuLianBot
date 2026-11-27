package bot

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	dg "github.com/bwmarrin/discordgo"
)

var linkFormat = regexp.MustCompile(`^[0-9a-fA-F]{8}$`)

func linkAccount(r *request) error {
	code := r.arg("code")
	if !linkFormat.MatchString(code) {
		return r.say(r.bi("Enter the eight-character code from your website account.", "請輸入網站帳戶提供的八位連結碼。"))
	}
	status, err := r.db.Link(r.ctx, code, r.user.ID)
	if err != nil {
		return err
	}
	switch status {
	case "linked":
		return r.say(r.bi("Discord account linked.", "已連結 Discord 帳戶。"))
	case "already_linked":
		return r.say(r.bi("This Discord account is already linked.", "此 Discord 帳戶已連結至另一個網站帳戶。"))
	default:
		return r.say(r.bi("Invalid or expired code.", "代碼無效或已過期。"))
	}
}

func positive(s string) (int64, bool) {
	if !numericID.MatchString(s) {
		return 0, false
	}
	v, err := strconv.ParseInt(s, 10, 64)
	return v, err == nil && v > 0
}

func events(r *request) error {
	if r.name == "events" {
		page := int64(1)
		if s := r.arg("page"); s != "" {
			var ok bool
			page, ok = positive(s)
			if !ok {
				return r.say(r.bi("Enter a positive page number.", "請輸入有效頁碼。"))
			}
		}
		list, err := r.db.Events(r.ctx, r.gid, r.user.ID, page)
		if err != nil {
			return err
		}
		if len(list) == 0 {
			return r.say(r.bi("No upcoming events on this page.", "這頁沒有即將開始的活動。"))
		}
		e := embed(r.bi("R6 events", "R6 活動"), "")
		for _, v := range list {
			line := fmt.Sprintf("%s · %s UTC\n%d/%d · %s %d", v.Mode, v.Start.UTC().Format("2006-01-02 15:04"), v.Joined, v.Capacity, r.bi("Waitlist", "候補"), v.Waiting)
			if v.Position > 0 {
				line += fmt.Sprintf(r.bi(" · Your position %d", " · 你排第 %d 位"), v.Position)
			} else if v.Seat == 2 {
				line += r.bi(" · Promoted", " · 已補位")
			} else if v.Seat == 1 {
				line += r.bi(" · Registered", " · 已報名")
			}
			field(e, fmt.Sprintf("#%d %s", v.ID, v.Title), line+fmt.Sprintf("\n%seventjoin %d", r.cfgNow.Prefix, v.ID))
		}
		e.Footer = &dg.MessageEmbedFooter{Text: fmt.Sprintf("%s %d", r.bi("Page", "頁"), page)}
		return r.embed(e)
	}
	id, ok := positive(r.arg("event_id"))
	if !ok {
		return r.say(r.bi("Enter a valid event ID.", "請輸入有效的活動 ID。"))
	}
	if r.name == "eventteams" {
		names, found, err := r.db.Participants(r.ctx, r.gid, id)
		if err != nil {
			return err
		}
		if !found {
			return r.say(r.bi("Event not found.", "找不到此活動。"))
		}
		if len(names) == 0 {
			return r.say(r.bi("No participants yet.", "此活動暫時未有人報名。"))
		}
		var a, b []string
		for i, n := range names {
			if i%2 == 0 {
				a = append(a, n)
			} else {
				b = append(b, n)
			}
		}
		lines := []string{fmt.Sprintf("#%d · %s A", id, r.bi("Team", "隊伍"))}
		lines = append(lines, a...)
		lines = append(lines, r.bi("Team B", "隊伍 B"))
		return r.pages(append(lines, b...))
	}
	res, err := r.db.Register(r.ctx, r.gid, r.user.ID, id, r.name == "eventjoin")
	if err != nil {
		return err
	}
	messages := map[string]string{
		"joined":         r.bi("Your seat is confirmed.", "已加入活動。"),
		"already_joined": r.bi("You are already registered.", "你已經報名此活動。"),
		"waitlisted":     fmt.Sprintf(r.bi("Waitlist position %d.", "已加入候補，你排第 %d 位。"), res.Position),
		"left":           r.bi("You have left the event.", "已退出活動。"),
		"left_waitlist":  r.bi("You have left the waitlist.", "已退出候補。"),
		"not_joined":     r.bi("You were not registered.", "你沒有報名此活動。"),
		"not_linked":     r.bi("Link your website account first.", "請先連結網站帳戶。"),
		"not_found":      r.bi("Event not found.", "找不到此活動。"),
	}
	return r.say(messages[res.Status])
}

func announce(r *request) error {
	target := r.cid
	if arg := r.arg("channel"); arg != "" {
		target = snow(arg)
	}
	ch := r.targetChannel(target)
	if ch == nil || ch.GuildID != r.gid {
		return r.say(r.bi("Channel not found in this server.", "找不到此伺服器的頻道。"))
	}
	text := strings.TrimSpace(r.arg("content"))
	if n := len([]rune(text)); n == 0 || n > 2000 {
		return r.say(r.bi("Announcement must contain 1–2000 characters.", "公告需為 1 至 2000 字。"))
	}
	if _, err := r.S.ChannelMessageSend(ch.ID, text, dg.WithContext(r.ctx)); err != nil {
		return err
	}
	return r.say(r.bi("Sent to ", "已發送至 ") + ch.Mention())
}
