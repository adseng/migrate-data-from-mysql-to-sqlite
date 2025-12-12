// report_template.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type ReportTemplate struct {
	ID          string
	Name        string
	PlanType    string
	IsDefault   int
	IsCurrent   int
	Report      *string
	IsDelete    int
	Description *string
	CreateTime  string
	UpdateTime  *string
}

func MigrateReportTemplate(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 report_template 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, name, plan_type, is_default, is_current, report,
		       is_delete, description, create_time, update_time
		FROM report_template`)
	if err != nil {
		log.Fatal("❌ 查询 report_template 失败:", err)
	}
	defer rows.Close()

	var records []ReportTemplate
	for rows.Next() {
		var r ReportTemplate
		var report, desc, updateTime sql.NullString
		err := rows.Scan(&r.ID, &r.Name, &r.PlanType, &r.IsDefault, &r.IsCurrent,
			&report, &r.IsDelete, &desc, &r.CreateTime, &updateTime)
		if err != nil {
			log.Fatal("❌ 扫描 report_template 失败:", err)
		}
		if report.Valid {
			r.Report = &report.String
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
		log.Fatal("❌ 遍历 report_template 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  report_template 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 report_template 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_report_template (
			name, plan_type, is_default, is_current, report,
			is_delete, description, create_time, update_time
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 report_template 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		_, err := stmt.Exec(
			rec.Name, rec.PlanType, rec.IsDefault, rec.IsCurrent, rec.Report,
			rec.IsDelete, rec.Description, rec.CreateTime, rec.UpdateTime,
		)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 report_template 失败 (id=%s): %v", rec.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 report_template 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 report_template 记录\n", len(records))
}
