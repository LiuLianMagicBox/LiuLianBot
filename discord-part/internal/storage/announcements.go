package storage

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
)

type Announcement struct {
	ID                                        int64
	Guild, Channel, Content, Token, Recipient string
	Promotion                                 bool
}

func (s *Store) Recover(ctx context.Context) error {
	_, err := s.ExecContext(ctx, "UPDATE website_announcements SET status='review' WHERE status='sending' AND (claimed_at IS NULL OR claimed_at<UTC_TIMESTAMP()-INTERVAL 15 MINUTE)")
	return err
}

func (s *Store) Claim(ctx context.Context) (*Announcement, error) {
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var a Announcement
	var channel sql.NullString
	var ticket sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT id,guild_id,channel_id,content,promotion_ticket FROM website_announcements
        WHERE status='scheduled' AND scheduled_at<=UTC_TIMESTAMP() AND (retry_after IS NULL OR retry_after<=UTC_TIMESTAMP())
        ORDER BY scheduled_at,id LIMIT 1 FOR UPDATE`).Scan(&a.ID, &a.Guild, &channel, &a.Content, &ticket)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.Channel = channel.String
	a.Promotion = ticket.Valid
	if a.Promotion {
		var recipient sql.NullString
		err = tx.QueryRowContext(ctx, "SELECT u.discord_user_id FROM website_event_participants ep JOIN website_events e ON e.id=ep.event_id JOIN website_users u ON u.id=ep.user_id WHERE ep.promoted_ticket=? AND "+openEvent, ticket.Int64).Scan(&recipient)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		a.Recipient = recipient.String
	}
	var token [16]byte
	rand.Read(token[:])
	a.Token = hex.EncodeToString(token[:])
	if _, err = tx.ExecContext(ctx, "UPDATE website_announcements SET status='sending',claimed_at=UTC_TIMESTAMP(),claim_token=? WHERE id=?", a.Token, a.ID); err != nil {
		return nil, err
	}
	return &a, tx.Commit()
}

func (s *Store) Finish(ctx context.Context, a *Announcement, status, receipt string) error {
	_, err := s.ExecContext(ctx, "UPDATE website_announcements SET status=?,discord_message_id=NULLIF(?,''),claim_token=NULL,retry_after=IF(?='scheduled',UTC_TIMESTAMP()+INTERVAL 1 MINUTE,NULL) WHERE id=? AND claim_token=? AND status IN ('sending','review')", status, receipt, status, a.ID, a.Token)
	return err
}
