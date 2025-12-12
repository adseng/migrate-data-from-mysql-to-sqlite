// task_content.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type TaskContent struct {
	ID          string
	TaskID      string
	ContentType string
	OldName     *string
	CurrentName *string
	Path        *string
	Content     *string
	Description *string
	CreateTime  string
	UpdateTime  *string
}

func MigrateTaskContent(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 task_content 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, task_id, content_type, old_name, current_name,
		       path, content, description, create_time, update_time
		FROM task_content`)
	if err != nil {
		log.Fatal("❌ 查询 task_content 失败:", err)
	}
	defer rows.Close()

	var records []TaskContent
	for rows.Next() {
		var r TaskContent
		var oldName, currName, path, content, desc, updateTime sql.NullString
		err := rows.Scan(&r.ID, &r.TaskID, &r.ContentType, &oldName, &currName,
			&path, &content, &desc, &r.CreateTime, &updateTime)
		if err != nil {
			log.Fatal("❌ 扫描 task_content 失败:", err)
		}
		if oldName.Valid {
			r.OldName = &oldName.String
		}
		if currName.Valid {
			r.CurrentName = &currName.String
		}
		if path.Valid {
			r.Path = &path.String
		}
		if content.Valid {
			r.Content = &content.String
		}
		if desc.Valid {
			r.Description = &desc.String
		}
		if updateTime.Valid {
			r.UpdateTime = &updateTime.String
		}
		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 task_content 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  task_content 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 task_content 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_task_content (
			task_id, content_type, old_name, current_name,
			path, content, description, create_time, update_time
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 task_content 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		// task_id 是 varchar(32) → INTEGER，有风险
		_, err := stmt.Exec(
			rec.TaskID, rec.ContentType, rec.OldName, rec.CurrentName,
			rec.Path, rec.Content, rec.Description, rec.CreateTime, rec.UpdateTime,
		)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 task_content 失败 (id=%s): %v", rec.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 task_content 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 task_content 记录\n", len(records))
}
