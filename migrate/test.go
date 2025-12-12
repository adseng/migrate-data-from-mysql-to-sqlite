// test.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type Test struct {
	ID                string
	PatientID         string
	PatientName       string
	SolutionID        string
	Status            string
	TestType          string
	SamplingRate      *int
	ChooseChannel     *string
	SystemPassChannel *string
	IsExistReport     int
	IsUseful          *string
	IsDelete          int
	StartTime         string
	EndTime           *string
}

func MigrateTest(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 test 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, patient_id, patient_name, solution_id, status, test_type,
		       sampling_rate, choose_channel, system_pass_channel, is_exist_report,
		       is_useful, is_delete, start_time, end_time
		FROM test`)
	if err != nil {
		log.Fatal("❌ 查询 test 失败:", err)
	}
	defer rows.Close()

	var records []Test
	for rows.Next() {
		var r Test
		var samplingRate sql.NullInt64
		var chooseCh, passCh, isUseful, endTime sql.NullString
		err := rows.Scan(&r.ID, &r.PatientID, &r.PatientName, &r.SolutionID, &r.Status, &r.TestType,
			&samplingRate, &chooseCh, &passCh, &r.IsExistReport,
			&isUseful, &r.IsDelete, &r.StartTime, &endTime)
		if err != nil {
			log.Fatal("❌ 扫描 test 失败:", err)
		}
		if samplingRate.Valid {
			val := int(samplingRate.Int64)
			r.SamplingRate = &val
		}
		if chooseCh.Valid {
			r.ChooseChannel = &chooseCh.String
		}
		if passCh.Valid {
			r.SystemPassChannel = &passCh.String
		}
		if isUseful.Valid {
			r.IsUseful = &isUseful.String
		}
		if endTime.Valid {
			r.EndTime = &endTime.String
		}
		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 test 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  test 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 test 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_test (
			patient_id, patient_name, solution_id, status, test_type,
			sampling_rate, choose_channel, system_pass_channel, is_exist_report,
			is_useful, is_delete, start_time, end_time
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 test 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		// patient_id, solution_id 是 varchar(32) → INTEGER，有风险
		_, err := stmt.Exec(
			rec.PatientID, rec.PatientName, rec.SolutionID, rec.Status, rec.TestType,
			rec.SamplingRate, rec.ChooseChannel, rec.SystemPassChannel, rec.IsExistReport,
			rec.IsUseful, rec.IsDelete, rec.StartTime, rec.EndTime,
		)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 test 失败 (id=%s): %v", rec.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 test 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 test 记录\n", len(records))
}
