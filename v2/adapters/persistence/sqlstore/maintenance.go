package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
)

// OpenExisting 供维护命令连接既有数据库，不执行建表、升级或旧库导入。
// readOnly 时在当前单连接启用数据库只读会话；不存在的 SQLite 文件拒绝创建。
func OpenExisting(ctx context.Context, dsn string, readOnly bool) (*DB, error) {
	driver := "mysql"
	if strings.HasPrefix(dsn, "file:") || strings.HasPrefix(dsn, "sqlite:") || !strings.Contains(dsn, "@tcp(") {
		driver = "sqlite"
		dsn = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(dsn, "sqlite:"), "file:"))
		info, err := os.Stat(dsn)
		if err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("维护数据库文件不存在")
		}
	}
	connection, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("维护数据库配置无效")
	}
	connection.SetMaxOpenConns(1)
	if err := connection.PingContext(ctx); err != nil {
		connection.Close()
		return nil, fmt.Errorf("维护数据库连接失败")
	}
	if readOnly {
		statement := `SET SESSION TRANSACTION READ ONLY`
		if driver == "sqlite" {
			statement = `PRAGMA query_only=ON`
		}
		if _, err := connection.ExecContext(ctx, statement); err != nil {
			connection.Close()
			return nil, fmt.Errorf("无法启用只读维护会话")
		}
	}
	return &DB{db: connection, driver: driver}, nil
}
