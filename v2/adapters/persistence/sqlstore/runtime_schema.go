package store

import "context"

// 扩展定义仅允许包内编译期常量，不能接收客户端的标识符或 SQL。
func (d *DB) ensureRuntimeColumn(ctx context.Context, table, column, definition string) error {
	exists := func() (bool, error) {
		query := `SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name=? AND column_name=?`
		if d.Driver() == "sqlite" {
			query = `SELECT COUNT(*) FROM pragma_table_info(?) WHERE name=?`
		}
		var n int
		err := d.db.QueryRowContext(ctx, query, table, column).Scan(&n)
		return n > 0, err
	}
	if found, err := exists(); err != nil || found {
		return err
	}
	_, err := d.db.ExecContext(ctx, `ALTER TABLE `+table+` ADD COLUMN `+column+` `+definition)
	if err != nil {
		if found, checkErr := exists(); checkErr == nil && found {
			return nil
		}
	}
	return err
}

func (d *DB) ensureRuntimeIndex(ctx context.Context, table, name, columns string) error {
	exists := func() (bool, error) {
		query := `SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema=DATABASE() AND table_name=? AND index_name=?`
		if d.Driver() == "sqlite" {
			query = `SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND tbl_name=? AND name=?`
		}
		var n int
		err := d.db.QueryRowContext(ctx, query, table, name).Scan(&n)
		return n > 0, err
	}
	if found, err := exists(); err != nil || found {
		return err
	}
	_, err := d.db.ExecContext(ctx, `CREATE INDEX `+name+` ON `+table+`(`+columns+`)`)
	if err != nil {
		if found, checkErr := exists(); checkErr == nil && found {
			return nil
		}
	}
	return err
}
