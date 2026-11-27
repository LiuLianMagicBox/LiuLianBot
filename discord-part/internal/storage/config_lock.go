package storage

import (
	"context"
	"errors"
)

// The companion website takes this same connection-scoped lock before replacing
// the Discord JSON file. Serialize both writers across processes.
func (s *Store) WithConfigLock(ctx context.Context, change func() error) error {
	conn, err := s.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	var acquired int
	if err = conn.QueryRowContext(ctx, "SELECT GET_LOCK('liulian-guild-config',5)").Scan(&acquired); err != nil {
		return err
	}
	if acquired != 1 {
		return errors.New("guild configuration is being updated, please retry")
	}
	defer conn.ExecContext(context.Background(), "DO RELEASE_LOCK('liulian-guild-config')")
	return change()
}
