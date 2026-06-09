// butian 一個簡單, 但也許不那麼簡單的數據導入工具
package main

import (

	// 匿名導入 mssql 驅動，會自動註冊到 database/sql

	"github.com/alctny/butian/db"
	"github.com/alctny/butian/logger"
	_ "github.com/microsoft/go-mssqldb"
)

func main() {
	dsn := `sqlserver://sa:xjysk@1213@36.108.172.219:1433?database=master&encrypt=disable`
	err := db.Init("mssql", dsn)
	if err != nil {
		logger.Error("error", err)
		return
	}

	logger.Info("啓動成功")

}
