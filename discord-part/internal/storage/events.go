package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"math"
	"strings"
	"time"
)

const openEvent = "e.visible=1 AND e.status='open' AND e.start_at>=UTC_TIMESTAMP()"

func (s *Store) Link(ctx context.Context, code, user string) (string, error) {
	sum := sha256.Sum256([]byte(strings.ToUpper(code)))
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var id int64
	var account, existing string
	err = tx.QueryRowContext(ctx, "SELECT id,user_id FROM website_link_codes WHERE code_hash=? AND used_at IS NULL AND expires_at>UTC_TIMESTAMP() ORDER BY id DESC LIMIT 1 FOR UPDATE", hex.EncodeToString(sum[:])).Scan(&id, &account)
	if errors.Is(err, sql.ErrNoRows) {
		return "invalid", nil
	}
	if err != nil {
		return "", err
	}
	err = tx.QueryRowContext(ctx, "SELECT id FROM website_users WHERE discord_user_id=?", user).Scan(&existing)
	if err == nil && existing != account {
		return "already_linked", nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE website_users SET discord_user_id=? WHERE id=?", user, account); mysqlError(err, 1062) {
		return "already_linked", nil
	} else if err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE website_link_codes SET used_at=UTC_TIMESTAMP() WHERE id=?", id); err != nil {
		return "", err
	}
	return "linked", tx.Commit()
}

type Event struct {
	ID                                        int64
	Title, Mode                               string
	Start                                     time.Time
	Capacity, Joined, Waiting, Position, Seat int
}

func (s *Store) Events(ctx context.Context, guild, user string, page int64) ([]Event, error) {
	if page < 1 || page-1 > math.MaxInt64/10 {
		return nil, nil
	}
	rows, err := s.QueryContext(ctx, `SELECT e.id,e.title,e.mode,e.start_at,e.max_players,COUNT(ep.user_id),
        (SELECT COUNT(*) FROM website_event_waitlist w WHERE w.event_id=e.id),
        (SELECT COUNT(*) FROM website_event_waitlist w WHERE w.event_id=e.id AND w.ticket <=
        (SELECT mine.ticket FROM website_event_waitlist mine JOIN website_users u ON u.id=mine.user_id WHERE mine.event_id=e.id AND u.discord_user_id=?)),
        MAX(CASE WHEN attendee.discord_user_id=? THEN IF(ep.promoted_ticket IS NULL,1,2) ELSE 0 END)
        FROM website_events e LEFT JOIN website_event_participants ep ON ep.event_id=e.id LEFT JOIN website_users attendee ON attendee.id=ep.user_id
        WHERE e.guild_id=? AND `+openEvent+" GROUP BY e.id ORDER BY e.start_at,e.id LIMIT 10 OFFSET ?", user, user, guild, (page-1)*10)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []Event
	for rows.Next() {
		var v Event
		if err = rows.Scan(&v.ID, &v.Title, &v.Mode, &v.Start, &v.Capacity, &v.Joined, &v.Waiting, &v.Position, &v.Seat); err != nil {
			return nil, err
		}
		events = append(events, v)
	}
	return events, rows.Err()
}

func (s *Store) Participants(ctx context.Context, guild string, id int64) ([]string, bool, error) {
	rows, err := s.QueryContext(ctx, "SELECT u.username FROM website_events e LEFT JOIN website_event_participants ep ON ep.event_id=e.id LEFT JOIN website_users u ON u.id=ep.user_id WHERE e.id=? AND e.guild_id=? AND "+openEvent+" ORDER BY ep.joined_at,u.username", id, guild)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var names []string
	found := false
	for rows.Next() {
		found = true
		var name sql.NullString
		if err = rows.Scan(&name); err != nil {
			return nil, false, err
		}
		if name.Valid {
			names = append(names, name.String)
		}
	}
	return names, found, rows.Err()
}

type Registration struct {
	Status   string
	Position int
}

func (s *Store) Register(ctx context.Context, guild, user string, id int64, join bool) (Registration, error) {
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return Registration{}, err
	}
	defer tx.Rollback()
	var cap int
	var account string
	err = tx.QueryRowContext(ctx, "SELECT e.max_players FROM website_events e WHERE e.id=? AND e.guild_id=? AND "+openEvent+" FOR UPDATE", id, guild).Scan(&cap)
	if errors.Is(err, sql.ErrNoRows) {
		return Registration{Status: "not_found"}, nil
	}
	if err != nil {
		return Registration{}, err
	}
	err = tx.QueryRowContext(ctx, "SELECT id FROM website_users WHERE discord_user_id=?", user).Scan(&account)
	if errors.Is(err, sql.ErrNoRows) {
		return Registration{Status: "not_linked"}, nil
	}
	if err != nil {
		return Registration{}, err
	}
	var result Registration
	if join {
		result, err = joinEvent(ctx, tx, id, account, cap)
	} else {
		result.Status, err = leaveEvent(ctx, tx, id, account, cap)
	}
	if err != nil {
		return result, err
	}
	return result, tx.Commit()
}

func joinEvent(ctx context.Context, tx *sql.Tx, id int64, user string, capacity int) (Registration, error) {
	var count, mine int
	var ticket int64
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*),COUNT(CASE WHEN user_id=? THEN 1 END) FROM website_event_participants WHERE event_id=?", user, id).Scan(&count, &mine); err != nil {
		return Registration{}, err
	}
	if mine > 0 {
		return Registration{Status: "already_joined"}, nil
	}
	err := tx.QueryRowContext(ctx, "SELECT ticket FROM website_event_waitlist WHERE event_id=? AND user_id=?", id, user).Scan(&ticket)
	if errors.Is(err, sql.ErrNoRows) {
		if count < capacity {
			_, err = tx.ExecContext(ctx, "INSERT INTO website_event_participants(event_id,user_id) VALUES(?,?)", id, user)
			return Registration{Status: "joined"}, err
		}
		var res sql.Result
		res, err = tx.ExecContext(ctx, "INSERT INTO website_event_waitlist(event_id,user_id) VALUES(?,?)", id, user)
		if err == nil {
			ticket, err = res.LastInsertId()
		}
	}
	if err != nil {
		return Registration{}, err
	}
	result := Registration{Status: "waitlisted"}
	err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM website_event_waitlist WHERE event_id=? AND ticket<=?", id, ticket).Scan(&result.Position)
	return result, err
}

func leaveEvent(ctx context.Context, tx *sql.Tx, id int64, user string, capacity int) (string, error) {
	res, err := tx.ExecContext(ctx, "DELETE FROM website_event_participants WHERE event_id=? AND user_id=?", id, user)
	if err != nil {
		return "", err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return "", err
	}
	if n == 0 {
		res, err = tx.ExecContext(ctx, "DELETE FROM website_event_waitlist WHERE event_id=? AND user_id=?", id, user)
		if err != nil {
			return "", err
		}
		n, err = res.RowsAffected()
		if n > 0 {
			return "left_waitlist", err
		}
		return "not_joined", err
	}
	var ticket int64
	var promoted string
	err = tx.QueryRowContext(ctx, "SELECT ticket,user_id FROM website_event_waitlist WHERE event_id=? AND (SELECT COUNT(*) FROM website_event_participants WHERE event_id=?)<? ORDER BY ticket LIMIT 1", id, id, capacity).Scan(&ticket, &promoted)
	if errors.Is(err, sql.ErrNoRows) {
		return "left", nil
	}
	if err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO website_event_participants(event_id,user_id,promoted_ticket) VALUES(?,?,?)", id, promoted, ticket); err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM website_event_waitlist WHERE ticket=?", ticket); err != nil {
		return "", err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO website_announcements(created_by,guild_id,promotion_ticket,content,scheduled_at) SELECT created_by,guild_id,?,CONCAT('候補已補上 / Seat confirmed: ',title,' (#',id,')'),UTC_TIMESTAMP() FROM website_events WHERE id=?", ticket, id)
	return "left", err
}
