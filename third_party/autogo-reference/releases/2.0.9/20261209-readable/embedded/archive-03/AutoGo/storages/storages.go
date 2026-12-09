package storages

import (
	"database/sql"
	"errors"
	"log"
	"strings"
	"sync"

	"github.com/Dasongzi1366/AutoGo/files"
	_ "github.com/Dasongzi1366/AutoGo/storages/sqlite3"
)

var (
	database   *sql.DB
	databaseMu sync.Mutex
)

// 首次实际使用时确定数据库位置；成功后复用，失败不缓存，允许后续重试。
func db() (*sql.DB, error) {
	databaseMu.Lock()
	defer databaseMu.Unlock()
	if database != nil {
		return database, nil
	}
	path := files.Path("storages.db")
	if path == "" {
		return nil, errors.New("无法确定 storages.db 的路径")
	}
	connection, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	connection.SetMaxOpenConns(1)
	connection.SetMaxIdleConns(1)
	if err := connection.Ping(); err != nil {
		connection.Close()
		return nil, err
	}
	database = connection
	return database, nil
}

func tableName(table string) string {
	if table == "" {
		table = "storages"
	}
	const quote = "\""
	return quote + strings.ReplaceAll(table, quote, quote+quote) + quote
}

func missingData(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || err != nil && strings.HasPrefix(err.Error(), "no such table: ")
}

func reportError(operation string, err error) {
	if err != nil {
		log.Printf("[AutoGo/storages] %s: %v", operation, err)
	}
}

// Get 从指定表中获取键值，不存在时返回空字符串。
func Get(table, key string) string {
	connection, err := db()
	if err != nil {
		reportError("Get", err)
		return ""
	}
	var value string
	err = connection.QueryRow("SELECT value FROM "+tableName(table)+" WHERE key = ?", key).Scan(&value)
	if !missingData(err) {
		reportError("Get", err)
	}
	return value
}

// Put 写入键值对，表不存在则自动创建。
func Put(table, key, value string) {
	connection, err := db()
	if err != nil {
		reportError("Put", err)
		return
	}
	name := tableName(table)
	_, err = connection.Exec("CREATE TABLE IF NOT EXISTS " + name + " (key TEXT NOT NULL PRIMARY KEY, value TEXT)")
	if err != nil {
		reportError("Put/create", err)
		return
	}
	_, err = connection.Exec("INSERT OR REPLACE INTO "+name+" (key, value) VALUES (?, ?)", key, value)
	reportError("Put", err)
}

// Remove 删除指定键。
func Remove(table, key string) {
	connection, err := db()
	if err != nil {
		reportError("Remove", err)
		return
	}
	_, err = connection.Exec("DELETE FROM "+tableName(table)+" WHERE key = ?", key)
	if !missingData(err) {
		reportError("Remove", err)
	}
}

// Contains 判断键是否存在。
func Contains(table, key string) bool {
	connection, err := db()
	if err != nil {
		reportError("Contains", err)
		return false
	}
	var exists bool
	err = connection.QueryRow("SELECT EXISTS(SELECT 1 FROM "+tableName(table)+" WHERE key = ?)", key).Scan(&exists)
	if !missingData(err) {
		reportError("Contains", err)
	}
	return exists
}

// GetAll 获取所有键值对。
func GetAll(table string) map[string]string {
	result := make(map[string]string)
	connection, err := db()
	if err != nil {
		reportError("GetAll", err)
		return result
	}
	rows, err := connection.Query("SELECT key, value FROM " + tableName(table))
	if err != nil {
		if !missingData(err) {
			reportError("GetAll", err)
		}
		return result
	}
	defer rows.Close()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			reportError("GetAll/scan", err)
			continue
		}
		result[key] = value
	}
	reportError("GetAll", rows.Err())
	return result
}

// Clear 清空指定表数据。
func Clear(table string) {
	connection, err := db()
	if err != nil {
		reportError("Clear", err)
		return
	}
	_, err = connection.Exec("DELETE FROM " + tableName(table))
	if !missingData(err) {
		reportError("Clear", err)
	}
}
