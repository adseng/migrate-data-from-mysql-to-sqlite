package main

import (
	"database/sql"
	"fmt"
	"log"
	"operation-tools/migrate"

	// 数据库驱动（副作用导入）
	_ "github.com/glebarez/sqlite"
	_ "github.com/go-sql-driver/mysql"

	// 配置解析
	"gopkg.in/ini.v1"
)

type Config struct {
	MySQL  MySQLConfig
	SQLite SQLiteConfig
}

type MySQLConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

type SQLiteConfig struct {
	Path string
}

func loadConfigINI(filename string) (*Config, error) {
	cfgFile, err := ini.Load(filename)
	if err != nil {
		return nil, fmt.Errorf("无法读取配置文件 %s: %w", filename, err)
	}

	cfg := &Config{}
	mysqlSec := cfgFile.Section("mysql")
	cfg.MySQL.Host = mysqlSec.Key("host").String()
	cfg.MySQL.Port = mysqlSec.Key("port").MustInt(3306)
	cfg.MySQL.User = mysqlSec.Key("user").String()
	cfg.MySQL.Password = mysqlSec.Key("password").String()
	cfg.MySQL.Database = mysqlSec.Key("database").String()

	sqliteSec := cfgFile.Section("sqlite")
	cfg.SQLite.Path = sqliteSec.Key("path").String()

	return cfg, nil
}

func main() {
	const configPath = "config.ini"

	cfg, err := loadConfigINI(configPath)
	if err != nil {
		log.Fatal("❌ 配置加载失败:", err)
	}
	fmt.Printf("✅ 已加载配置: MySQL=%s:%d, SQLite=%s\n",
		cfg.MySQL.Host, cfg.MySQL.Port, cfg.SQLite.Path)

	// 连接 MySQL
	mysqlDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true",
		cfg.MySQL.User, cfg.MySQL.Password, cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.Database)
	mysqlDB, err := sql.Open("mysql", mysqlDSN)
	if err != nil {
		log.Fatal("❌ 无法连接 MySQL:", err)
	}
	defer mysqlDB.Close()

	if err := mysqlDB.Ping(); err != nil {
		log.Fatal("❌ MySQL 连接失败:", err)
	}
	fmt.Println("✅ 成功连接 MySQL")

	// 连接 SQLite
	sqliteDB, err := sql.Open("sqlite", cfg.SQLite.Path)
	if err != nil {
		log.Fatal("❌ 无法打开 SQLite:", err)
	}
	defer sqliteDB.Close()
	fmt.Println("✅ 成功连接 SQLite")

	// === 执行迁移 ===
	migrate.MigrateBehaviorRecord(mysqlDB, sqliteDB)
	migrate.MigrateBrainArea(mysqlDB, sqliteDB)
	migrate.MigrateCategory(mysqlDB, sqliteDB)
	migrate.MigrateConfig(mysqlDB, sqliteDB)
	migrate.MigrateDefaultSolution(mysqlDB, sqliteDB)
	migrate.MigrateDict(mysqlDB, sqliteDB)
	migrate.MigrateDictItem(mysqlDB, sqliteDB)
	migrate.MigrateGoTask(mysqlDB, sqliteDB)
	migrate.MigrateLaserCap(mysqlDB, sqliteDB)
	migrate.MigratePath(mysqlDB, sqliteDB)
	migrate.MigratePatientSolution(mysqlDB, sqliteDB)
	migrate.MigratePlan(mysqlDB, sqliteDB)
	migrate.MigrateProductAuthority(mysqlDB, sqliteDB)
	migrate.MigrateProductInfo(mysqlDB, sqliteDB)
	migrate.MigrateReportTemplate(mysqlDB, sqliteDB)
	migrate.MigrateSolution(mysqlDB, sqliteDB)
	migrate.MigrateTask(mysqlDB, sqliteDB)
	migrate.MigrateTaskContent(mysqlDB, sqliteDB)
	migrate.MigrateTaskItem(mysqlDB, sqliteDB)
	migrate.MigrateTest(mysqlDB, sqliteDB)

	fmt.Println("\n✨ 所有数据迁移完成！")

	// 结束
	// fmt.Scanln()
}
