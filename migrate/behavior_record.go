package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

// BehaviorRecord 表示 MySQL 的 behavior_record 行
type BehaviorRecord struct {
	ID         string
	TestID     string
	BlockNum   int
	Num        *int
	Type       int
	Result     int
	Duration   int
	CreateTime *string
}

// MigrateBehaviorRecord 从 MySQL 迁移 behavior_record 到 SQLite 的 t_behavior_record
func MigrateBehaviorRecord(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 behavior_record 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, test_id, block_num, num, type, result, duration, create_time
		FROM behavior_record`)
	if err != nil {
		log.Fatal("❌ 查询 MySQL behavior_record 表失败:", err)
	}
	defer rows.Close()

	var records []BehaviorRecord
	for rows.Next() {
		var r BehaviorRecord
		var createTime sql.NullTime

		err := rows.Scan(&r.ID, &r.TestID, &r.BlockNum, &r.Num, &r.Type, &r.Result, &r.Duration, &createTime)
		if err != nil {
			log.Fatal("❌ 扫描 behavior_record 行失败:", err)
		}

		if createTime.Valid {
			str := createTime.Time.Format("2006-01-02 15:04:05")
			r.CreateTime = &str
		}
		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 behavior_record 结果出错:", err)
	}

	fmt.Printf("📥 读取到 %d 条 behavior_record 记录\n", len(records))

	if len(records) == 0 {
		fmt.Println("ℹ️  behavior_record 表无数据，跳过迁移")
		return
	}

	// 开启事务
	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 无法开启 SQLite 事务 (behavior_record):", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_behavior_record (id, test_id, block_num, num, type, result, duration, create_time)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 t_behavior_record 插入语句失败:", err)
	}
	defer stmt.Close()

	for _, r := range records {
		_, err := stmt.Exec(r.ID, r.TestID, r.BlockNum, r.Num, r.Type, r.Result, r.Duration, r.CreateTime)
		if err != nil {
			tx.Rollback()
			log.Fatal("❌ 插入 t_behavior_record 失败:", err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 behavior_record 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条记录到 t_behavior_record\n", len(records))
}
