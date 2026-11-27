package storage

type migration struct {
	version, name string
	steps         []string
}

var migrations = []migration{
	{"001", "create guild_log_channels table", []string{
		"CREATE TABLE IF NOT EXISTS guild_log_channels ( guild_id BIGINT PRIMARY KEY, channel_id BIGINT NOT NULL, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP )",
	}},
	{"002", "create guild_roller_channels table", []string{
		"CREATE TABLE IF NOT EXISTS guild_roller_channels ( guild_id BIGINT PRIMARY KEY, channel_id BIGINT NOT NULL, dm_result TINYINT NOT NULL DEFAULT 1, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP )",
		"ALTER TABLE guild_roller_channels ADD COLUMN dm_result TINYINT NOT NULL DEFAULT 1",
	}},
	{"003", "create legacy private_voice_channels table", []string{
		"CREATE TABLE IF NOT EXISTS private_voice_channels ( id INT AUTO_INCREMENT PRIMARY KEY, guild_id BIGINT NOT NULL, channel_id BIGINT NOT NULL, owner_id BIGINT NOT NULL, config_json JSON, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP )",
	}},
	{"004", "normalize private voice persistence", []string{
		"CREATE TABLE IF NOT EXISTS private_voice_channels (id INT AUTO_INCREMENT PRIMARY KEY, guild_id BIGINT NOT NULL, channel_id BIGINT NOT NULL, owner_id BIGINT NOT NULL, config_json JSON, config_type VARCHAR(16) NOT NULL DEFAULT 'private', trigger_guild_id BIGINT NULL, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP)",
		"ALTER TABLE private_voice_channels ADD COLUMN config_type VARCHAR(16) NOT NULL DEFAULT 'private'",
		"ALTER TABLE private_voice_channels ADD COLUMN trigger_guild_id BIGINT NULL",
		"UPDATE private_voice_channels SET config_type=COALESCE(JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.type')), 'private'), trigger_guild_id=CASE WHEN JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.type'))='trigger' THEN guild_id ELSE NULL END, updated_at=updated_at",
		"deduplicate",
		"ALTER TABLE private_voice_channels ADD UNIQUE KEY uq_private_voice_channel (channel_id)",
		"ALTER TABLE private_voice_channels ADD UNIQUE KEY uq_private_voice_trigger_guild (trigger_guild_id)",
	}},
	{"005", "create self role table", []string{
		"CREATE TABLE IF NOT EXISTS guild_self_roles (guild_id BIGINT NOT NULL, role_id BIGINT NOT NULL, role_name VARCHAR(100) NOT NULL, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, PRIMARY KEY (guild_id, role_id))",
	}},
	{"006", "create activity stats table", []string{
		"CREATE TABLE IF NOT EXISTS guild_activity_stats (guild_id BIGINT NOT NULL, day DATE NOT NULL, command_count INT NOT NULL DEFAULT 0, voice_joins INT NOT NULL DEFAULT 0, PRIMARY KEY (guild_id, day))",
	}},
	{"007", "create Discord guild metadata table", []string{
		"CREATE TABLE IF NOT EXISTS discord_guild_metadata (guild_id BIGINT PRIMARY KEY, guild_name VARCHAR(100) NOT NULL, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP)",
	}},
	{"008", "enable scheduled announcement dispatch", []string{
		"ALTER TABLE website_announcements MODIFY status ENUM('scheduled', 'sending', 'sent', 'cancelled', 'review') NOT NULL DEFAULT 'scheduled'",
	}},
	{"009", "create Discord guild channel metadata table", []string{
		"CREATE TABLE IF NOT EXISTS discord_guild_channels (guild_id BIGINT NOT NULL, channel_id BIGINT NOT NULL, channel_name VARCHAR(100) NOT NULL, channel_type VARCHAR(16) NOT NULL DEFAULT 'text', PRIMARY KEY (guild_id, channel_id), INDEX idx_guild_channel_name (guild_id, channel_name))",
	}},
	{"010", "add Discord guild owner metadata", []string{
		"ALTER TABLE discord_guild_metadata ADD COLUMN owner_id BIGINT NULL",
	}},
	{"011", "create categorized log channel settings", []string{
		"CREATE TABLE IF NOT EXISTS guild_log_channel_settings (guild_id BIGINT NOT NULL, log_type VARCHAR(30) NOT NULL, channel_id BIGINT NOT NULL, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP, PRIMARY KEY (guild_id, log_type))",
	}},
	{"012", "add Discord guild channel type metadata", []string{
		"ALTER TABLE discord_guild_channels ADD COLUMN channel_type VARCHAR(16) NOT NULL DEFAULT 'text'",
	}},
}
