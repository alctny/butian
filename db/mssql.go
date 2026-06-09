// Package db 提供了對 MSSQL 數據庫的訪問和操作功能
package db

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/alctny/butian/logger"
)

func initMssql(dsn string) error {
	db, err := sql.Open("mssql", dsn)
	if err != nil {
		return errors.Join(err, errors.New("dsn 錯誤"))
	}

	// 4. 設定連接池參數（推薦最佳實踐）
	db.SetMaxOpenConns(10)           // 最大允許打開的連接數
	db.SetMaxIdleConns(5)            // 最大閒置連接數
	db.SetConnMaxLifetime(time.Hour) // 連接的最長生命週期

	// 5. 測試驗證連接是否真正成功
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = db.PingContext(ctx)
	if err != nil {
		return errors.Join(err, errors.New("連接數據庫失敗"))
	}
	logger.Info("連接數據庫成功")

	// 6. 範例：執行一個簡單的查詢（獲取 SQL Server 版本）
	var version string
	err = db.QueryRowContext(ctx, "SELECT @@VERSION").Scan(&version)
	if err != nil {
		return errors.Join(err, errors.New("查詢失敗"))
	}
	logger.Info("", "dbVersion", version)

	var dbName string
	err = db.QueryRow("SELECT DB_NAME()").Scan(&dbName)
	if err != nil {
		return errors.Join(err, errors.New("查詢失敗"))
	}
	logger.Info("", "dbName", dbName)

	return nil
}
