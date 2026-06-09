// Package config 應用程序配置
package config

// Config 應用程序配置
type Config struct {
	DB DB `yaml:"db"`
}

// DB 數據庫配置
type DB struct {
	DBType string `yaml:"db_type"`
	DSN    string `yaml:"dsn"`
}

// DSN 數據庫連接字符串配置
type DSN struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"db_name"`
}
