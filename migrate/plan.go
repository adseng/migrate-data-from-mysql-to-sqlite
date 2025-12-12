// plan.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type Plan struct {
	ID          string
	Name        string
	Description *string
	Time        int
	Type        string
	Intro       *string
	Details     *string
	IsInternal  int
	IsReport    int
	IsDefault   int
	IsEdit      int
	CreateTime  *string
	UpdateTime  *string
}

func MigratePlan(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 plan 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, name, description, time, type, intro, details,
		       is_internal, is_report, is_default, is_edit,
		       create_time, update_time
		FROM plan`)
	if err != nil {
		log.Fatal("❌ 查询 plan 失败:", err)
	}
	defer rows.Close()

	var records []Plan
	for rows.Next() {
		var r Plan
		var desc, intro, details, createTime, updateTime sql.NullString
		err := rows.Scan(&r.ID, &r.Name, &desc, &r.Time, &r.Type, &intro, &details,
			&r.IsInternal, &r.IsReport, &r.IsDefault, &r.IsEdit,
			&createTime, &updateTime)
		if err != nil {
			log.Fatal("❌ 扫描 plan 失败:", err)
		}
		if desc.Valid {
			r.Description = &desc.String
		}
		if intro.Valid {
			r.Intro = &intro.String
		}
		if details.Valid {
			r.Details = &details.String
		}
		if createTime.Valid {
			r.CreateTime = &createTime.String
		}
		if updateTime.Valid {
			r.UpdateTime = &updateTime.String
		}
		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 plan 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  plan 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 plan 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_plan (
			name, description, time, type, intro, details,
			is_internal, is_report, is_default, is_edit,
			create_time, update_time
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 plan 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		_, err := stmt.Exec(
			rec.Name, rec.Description, rec.Time, rec.Type, rec.Intro, rec.Details,
			rec.IsInternal, rec.IsReport, rec.IsDefault, rec.IsEdit,
			rec.CreateTime, rec.UpdateTime,
		)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 plan 失败 (id=%s): %v", rec.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 plan 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 plan 记录\n", len(records))
}
