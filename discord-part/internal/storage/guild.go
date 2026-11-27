package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

func (s *Store) RollChannel(ctx context.Context, guild string) (string, bool, error) {
	var id string
	var dm bool
	err := s.QueryRowContext(ctx, "SELECT channel_id,dm_result FROM guild_roller_channels WHERE guild_id=?", guild).Scan(&id, &dm)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return id, dm, err
}

func (s *Store) SetRollChannel(ctx context.Context, guild, ch string, dm bool) error {
	_, err := s.ExecContext(ctx, "INSERT INTO guild_roller_channels(guild_id,channel_id,dm_result) VALUES(?,?,?) ON DUPLICATE KEY UPDATE channel_id=VALUES(channel_id),dm_result=VALUES(dm_result)", guild, ch, dm)
	return err
}

func (s *Store) SetLog(ctx context.Context, guild, kind, ch string) error {
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if kind == "all" {
		if _, err = tx.ExecContext(ctx, "INSERT INTO guild_log_channels(guild_id,channel_id) VALUES(?,?) ON DUPLICATE KEY UPDATE channel_id=VALUES(channel_id)", guild, ch); err == nil {
			_, err = tx.ExecContext(ctx, "DELETE FROM guild_log_channel_settings WHERE guild_id=?", guild)
		}
	} else {
		_, err = tx.ExecContext(ctx, "INSERT INTO guild_log_channel_settings(guild_id,log_type,channel_id) VALUES(?,?,?) ON DUPLICATE KEY UPDATE channel_id=VALUES(channel_id)", guild, kind, ch)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Logs(ctx context.Context, guild string) (map[string]string, error) {
	rows, err := s.QueryContext(ctx, `SELECT 'all',channel_id FROM guild_log_channels WHERE guild_id=?
        AND NOT EXISTS(SELECT 1 FROM guild_log_channel_settings WHERE guild_id=? AND log_type='all')
        UNION ALL SELECT log_type,channel_id FROM guild_log_channel_settings WHERE guild_id=?`, guild, guild, guild)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, id string
		if err = rows.Scan(&k, &id); err != nil {
			return nil, err
		}
		out[k] = id
	}
	return out, rows.Err()
}

type Role struct{ ID, Name string }

func (s *Store) Roles(ctx context.Context, guild string) ([]Role, error) {
	rows, err := s.QueryContext(ctx, "SELECT role_id,role_name FROM guild_self_roles WHERE guild_id=? ORDER BY role_name,role_id", guild)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Role
	for rows.Next() {
		var r Role
		if err = rows.Scan(&r.ID, &r.Name); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type Channel struct{ ID, Name, Type string }

func (s *Store) SyncGuild(ctx context.Context, guild, name, owner string, channels []Channel) error {
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "INSERT INTO discord_guild_metadata(guild_id,guild_name,owner_id) VALUES(?,?,NULLIF(?,'')) ON DUPLICATE KEY UPDATE guild_name=VALUES(guild_name),owner_id=VALUES(owner_id)", guild, name, owner); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM discord_guild_channels WHERE guild_id=?", guild); err != nil {
		return err
	}
	for _, ch := range channels {
		if _, err = tx.ExecContext(ctx, "INSERT INTO discord_guild_channels(guild_id,channel_id,channel_name,channel_type) VALUES(?,?,?,?)", guild, ch.ID, ch.Name, ch.Type); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) Count(ctx context.Context, guild string, voice bool) error {
	commands, joins := 1, 0
	if voice {
		commands, joins = 0, 1
	}
	_, err := s.ExecContext(ctx, "INSERT INTO guild_activity_stats(guild_id,day,command_count,voice_joins) VALUES(?,UTC_DATE(),?,?) ON DUPLICATE KEY UPDATE command_count=command_count+VALUES(command_count),voice_joins=voice_joins+VALUES(voice_joins)", guild, commands, joins)
	return err
}

func (s *Store) Trigger(ctx context.Context, guild string) (string, error) {
	var ch string
	err := s.QueryRowContext(ctx, "SELECT channel_id FROM private_voice_channels WHERE guild_id=? AND config_type='trigger' LIMIT 1", guild).Scan(&ch)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return ch, err
}

func (s *Store) SetTrigger(ctx context.Context, guild, ch, owner string) error {
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if ch == "" {
		_, err = tx.ExecContext(ctx, "DELETE FROM private_voice_channels WHERE guild_id=? AND config_type='trigger'", guild)
		if err != nil {
			return err
		}
		return tx.Commit()
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM private_voice_channels WHERE guild_id=? AND config_type='trigger' AND channel_id<>?", guild, ch); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO private_voice_channels
        (guild_id,channel_id,owner_id,config_json,config_type,trigger_guild_id)
        VALUES(?,?,?,JSON_OBJECT('type','trigger'),'trigger',?)
        ON DUPLICATE KEY UPDATE channel_id=VALUES(channel_id),owner_id=VALUES(owner_id),
        config_json=VALUES(config_json),config_type='trigger',trigger_guild_id=VALUES(trigger_guild_id)`, guild, ch, owner, guild)
	if err != nil {
		return err
	}
	return tx.Commit()
}

type Voice struct{ Guild, ID, Owner string }

func (s *Store) PrivateChannels(ctx context.Context, guild string) ([]Voice, error) {
	query := "SELECT guild_id,channel_id,owner_id FROM private_voice_channels WHERE config_type='private'"
	var args []any
	if guild != "" {
		query += " AND guild_id=?"
		args = append(args, guild)
	}
	rows, err := s.QueryContext(ctx, query+" ORDER BY updated_at DESC,id DESC", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Voice
	for rows.Next() {
		var v Voice
		if err = rows.Scan(&v.Guild, &v.ID, &v.Owner); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) OwnedChannel(ctx context.Context, guild, user string) (string, error) {
	var ch string
	err := s.QueryRowContext(ctx, "SELECT channel_id FROM private_voice_channels WHERE guild_id=? AND owner_id=? AND config_type='private' ORDER BY updated_at DESC,id DESC LIMIT 1", guild, user).Scan(&ch)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return ch, err
}

func (s *Store) AddVoice(ctx context.Context, v Voice, name string) error {
	data, _ := json.Marshal(map[string]string{"type": "private", "name": name})
	_, err := s.ExecContext(ctx, "INSERT INTO private_voice_channels(guild_id,channel_id,owner_id,config_json,config_type) VALUES(?,?,?,?,'private')", v.Guild, v.ID, v.Owner, string(data))
	return err
}
