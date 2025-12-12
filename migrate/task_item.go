// task_item.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type TaskItem struct {
	ID        string
	TaskID    string
	Item      *string
	ItemName  string
	ItemIndex int
	ItemTime  int
	IsCurrent int
}

func MigrateTaskItem(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 task_item 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, task_id, item, item_name, item_index, item_time, is_current
		FROM task_item`)
	if err != nil {
		log.Fatal("❌ 查询 task_item 失败:", err)
	}
	defer rows.Close()

	var records []TaskItem
	for rows.Next() {
		var r TaskItem
		var item sql.NullString
		err := rows.Scan(&r.ID, &r.TaskID, &item, &r.ItemName, &r.ItemIndex, &r.ItemTime, &r.IsCurrent)
		if err != nil {
			log.Fatal("❌ 扫描 task_item 失败:", err)
		}
		if item.Valid {
			r.Item = &item.String
		}
		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 task_item 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  task_item 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 task_item 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_task_item (task_id, item, item_name, item_index, item_time, is_current)
		VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 task_item 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		// task_id 是 varchar(32) → INTEGER，有风险
		_, err := stmt.Exec(rec.TaskID, rec.Item, rec.ItemName, rec.ItemIndex, rec.ItemTime, rec.IsCurrent)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 task_item 失败 (id=%s): %v", rec.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 task_item 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 task_item 记录\n", len(records))
}
