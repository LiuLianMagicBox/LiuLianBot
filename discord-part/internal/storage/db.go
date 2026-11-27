package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

type Store struct{ *sql.DB }

func Open(ctx context.Context, path string) (*Store, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	type settings struct {
		Host, User, Password, Database, Charset string
		Port                                    int
	}
	var doc struct {
		MySQL  *settings `json:"mysql"`
		Legacy *settings `json:"mysql_config"`
	}
	if err = json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	p := doc.MySQL
	if p == nil {
		p = doc.Legacy
	}
	if p == nil {
		return nil, errors.New("missing mysql or mysql_config settings")
	}
	if p.Host == "" {
		p.Host = "localhost"
	}
	if p.Port == 0 {
		p.Port = 3306
	}
	if p.Database == "" {
		p.Database = "discordbot"
	}
	if p.Charset == "" {
		p.Charset = "utf8mb4"
	}
	cfg := mysql.NewConfig()
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(p.Host, strconv.Itoa(p.Port))
	cfg.User = p.User
	cfg.Passwd = p.Password
	cfg.DBName = p.Database
	cfg.ParseTime = true
	cfg.Timeout = 10 * time.Second
	cfg.ReadTimeout = 30 * time.Second
	cfg.WriteTimeout = 30 * time.Second
	if err = cfg.Apply(mysql.Charset(p.Charset, "")); err != nil {
		return nil, err
	}
	cfg.Params = map[string]string{"time_zone": "'+00:00'"}
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(8)
	db.SetConnMaxLifetime(4 * time.Minute)
	if err = db.PingContext(ctx); mysqlError(err, 1049) {
		server := cfg.Clone()
		server.DBName = ""
		var c *sql.DB
		con, e := mysql.NewConnector(server)
		if e == nil {
			c = sql.OpenDB(con)
			_, e = c.ExecContext(ctx, "CREATE DATABASE IF NOT EXISTS `"+strings.ReplaceAll(p.Database, "`", "``")+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
			c.Close()
		}
		err = e
		if err == nil {
			err = db.PingContext(ctx)
		}
	}
	if err == nil {
		err = Migrate(ctx, db)
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

func mysqlError(err error, code uint16) bool {
	var e *mysql.MySQLError
	return errors.As(err, &e) && e.Number == code
}

func Migrate(ctx context.Context, db *sql.DB) error {
	c, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer c.Close()
	var locked int
	if err = c.QueryRowContext(ctx, "SELECT GET_LOCK(SHA2(CONCAT(DATABASE(), '/liulianbot'),256),30)").Scan(&locked); err != nil {
		return err
	}
	if locked != 1 {
		return errors.New("timed out waiting for bot database migrations")
	}
	defer c.ExecContext(context.Background(), "DO RELEASE_LOCK(SHA2(CONCAT(DATABASE(), '/liulianbot'),256))")
	var website int
	if err = c.QueryRowContext(ctx, "SELECT COUNT(*) FROM website_schema_migrations WHERE version='029'").Scan(&website); err != nil && !mysqlError(err, 1146) {
		return fmt.Errorf("check companion migrations: %w", err)
	}
	if website == 0 {
		return errors.New("initialize LiuLianWEB through migration 029 before starting the bot")
	}
	_, err = c.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations(version VARCHAR(255) PRIMARY KEY,name VARCHAR(255) NOT NULL,applied_at DATETIME DEFAULT CURRENT_TIMESTAMP)")
	if err != nil {
		return err
	}
	for _, m := range migrations {
		var applied int
		if err = c.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version=?", m.version).Scan(&applied); err != nil {
			return err
		}
		if applied != 0 {
			continue
		}
		for _, stmt := range m.steps {
			if stmt == "deduplicate" {
				err = deduplicateVoice(ctx, c)
			} else {
				_, err = c.ExecContext(ctx, stmt)
			}
			if err != nil && !(strings.HasPrefix(stmt, "ALTER TABLE") && (mysqlError(err, 1060) || mysqlError(err, 1061))) {
				return fmt.Errorf("migration %s: %w", m.version, err)
			}
		}
		if _, err = c.ExecContext(ctx, "INSERT INTO schema_migrations(version,name) VALUES(?,?)", m.version, m.name); err != nil {
			return err
		}
	}
	return nil
}

func deduplicateVoice(ctx context.Context, c *sql.Conn) error {
	rows, err := c.QueryContext(ctx, "SELECT id,guild_id,channel_id,config_type FROM private_voice_channels ORDER BY updated_at DESC,id DESC")
	if err != nil {
		return err
	}
	channels, triggers := map[string]bool{}, map[string]bool{}
	var duplicates []int64
	for rows.Next() {
		var id int64
		var guild, channel, kind string
		if err = rows.Scan(&id, &guild, &channel, &kind); err != nil {
			rows.Close()
			return err
		}
		if channels[channel] || (kind == "trigger" && triggers[guild]) {
			duplicates = append(duplicates, id)
			continue
		}
		channels[channel] = true
		if kind == "trigger" {
			triggers[guild] = true
		}
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	for _, id := range duplicates {
		if _, err = c.ExecContext(ctx, "DELETE FROM private_voice_channels WHERE id=?", id); err != nil {
			return err
		}
	}
	return nil
}
