// patient_solution.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type PatientSolution struct {
	ID         string
	PatientID  string
	SolutionID string
	OrderNum   int
	CreateTime *string
	UpdateTime *string
}

func MigratePatientSolution(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 patient_solution 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, patient_id, solution_id, order_num, create_time, update_time
		FROM patient_solution`)
	if err != nil {
		log.Fatal("❌ 查询 patient_solution 失败:", err)
	}
	defer rows.Close()

	var records []PatientSolution
	for rows.Next() {
		var r PatientSolution
		var createTime, updateTime sql.NullString
		err := rows.Scan(&r.ID, &r.PatientID, &r.SolutionID, &r.OrderNum, &createTime, &updateTime)
		if err != nil {
			log.Fatal("❌ 扫描 patient_solution 失败:", err)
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
		log.Fatal("❌ 遍历 patient_solution 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  patient_solution 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 patient_solution 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_patient_solution (patient_id, solution_id, order_num, create_time, update_time)
		VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 patient_solution 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		// patient_id, solution_id 是 varchar(32) → INTEGER，有风险
		_, err := stmt.Exec(rec.PatientID, rec.SolutionID, rec.OrderNum, rec.CreateTime, rec.UpdateTime)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 patient_solution 失败: %v", err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 patient_solution 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 patient_solution 记录\n", len(records))
}
