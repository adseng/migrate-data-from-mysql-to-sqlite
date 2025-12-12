// go_task.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type GoTask struct {
	ID         string
	ImageName  string
	TaskType   int
	CreateTime string
	UpdateTime *string
}

func MigrateGoTask(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 go_task 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, image_name, task_type, create_time, update_time
		FROM go_task`)
	if err != nil {
		log.Fatal("❌ 查询 go_task 失败:", err)
	}
	defer rows.Close()

	var records []GoTask
	for rows.Next() {
		var r GoTask
		var updateTime sql.NullString
		err := rows.Scan(&r.ID, &r.ImageName, &r.TaskType, &r.CreateTime, &updateTime)
		if err != nil {
			log.Fatal("❌ 扫描 go_task 失败:", err)
		}
		if updateTime.Valid {
			r.UpdateTime = &updateTime.String
		}
		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 go_task 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  go_task 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 go_task 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_go_task (image_name, task_type, create_time, update_time)
		VALUES (?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 go_task 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		_, err := stmt.Exec(rec.ImageName, rec.TaskType, rec.CreateTime, rec.UpdateTime)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 go_task 失败 (id=%s): %v", rec.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 go_task 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 go_task 记录\n", len(records))
}
