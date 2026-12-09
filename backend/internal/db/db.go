// Package db は MySQL への接続を管理する。
package db

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/go-sql-driver/mysql"
)

// Open は環境変数から接続設定を読み、接続プールを返す。
//
// ローカル: DB_HOST / DB_PORT で TCP 接続する。
// Cloud Run: INSTANCE_UNIX_SOCKET (/cloudsql/<project>:<region>:<instance>) で
// Cloud SQL の Unix ソケットに接続する。
func Open() (*sql.DB, error) {
	cfg := mysql.NewConfig()
	cfg.User = getenv("DB_USER", "app")
	cfg.Passwd = getenv("DB_PASSWORD", "app")
	cfg.DBName = getenv("DB_NAME", "hackathon")
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.Params = map[string]string{"charset": "utf8mb4"}

	if socket := os.Getenv("INSTANCE_UNIX_SOCKET"); socket != "" {
		cfg.Net = "unix"
		cfg.Addr = socket
	} else {
		cfg.Net = "tcp"
		cfg.Addr = fmt.Sprintf("%s:%s", getenv("DB_HOST", "127.0.0.1"), getenv("DB_PORT", "3307"))
	}

	conn, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(10)
	conn.SetMaxIdleConns(5)
	conn.SetConnMaxLifetime(30 * time.Minute)
	return conn, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
