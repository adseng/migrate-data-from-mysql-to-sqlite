// task.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type Task struct {
	ID          string
	PlanID      string
	TaskName    string
	Description *string
	TaskType    int
	TaskIndex   int
	TaskTime    int
	Mark        *string
	CreateTime  string
	UpdateTime  *string
}

func MigrateTask(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 task 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, plan_id, task_name, description, task_type,
		       task_index, task_time, mark, create_time, update_time
		FROM task`)
	if err != nil {
		log.Fatal("❌ 查询 task 失败:", err)
	}
	defer rows.Close()

	var records []Task
	for rows.Next() {
		var r Task
		var desc, mark, updateTime sql.NullString
		err := rows.Scan(&r.ID, &r.PlanID, &r.TaskName, &desc, &r.TaskType,
			&r.TaskIndex, &r.TaskTime, &mark, &r.CreateTime, &updateTime)
		if err != nil {
			log.Fatal("❌ 扫描 task 失败:", err)
		}
		if desc.Valid {
			r.Description = &desc.String
		}
		if mark.Valid {
			r.Mark = &mark.String
		}
		if updateTime.Valid {
			r.UpdateTime = &updateTime.String
		}
		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 task 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  task 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 task 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_task (
			plan_id, task_name, description, task_type,
			task_index, task_time, mark, create_time, update_time
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 task 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		// plan_id 是 varchar(32) → INTEGER，有风险
		_, err := stmt.Exec(
			rec.PlanID, rec.TaskName, rec.Description, rec.TaskType,
			rec.TaskIndex, rec.TaskTime, rec.Mark, rec.CreateTime, rec.UpdateTime,
		)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 task 失败 (id=%s): %v", rec.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 task 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 task 记录\n", len(records))
}
