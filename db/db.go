package db

import (
	"fmt"
)

func Init(dbTyp, dsn string) error {
	switch dbTyp {
	case "mssql":
		return initMssql(dsn)
	default:
		return fmt.Errorf("不支持的數據庫類型: %s", dbTyp)
	}
}
