// config.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type Config struct {
	ID               string
	PageSamplingRate int
	Organization     *string
	SubOrganization  *string
	FilePath         *string
	ExportPath       *string
	IsSaveReport     *int
	StimFreq         *float64
	StimCount        *float64
	StimTime         *float64
	IntervalTime     *float64
}

func MigrateConfig(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 config 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, page_sampling_rate, organization, sub_organization,
		       file_path, export_path, is_save_report, stim_freq,
		       stim_count, stim_time, interval_time
		FROM config`)
	if err != nil {
		log.Fatal("❌ 查询 config 失败:", err)
	}
	defer rows.Close()

	var records []Config
	for rows.Next() {
		var c Config
		var org, subOrg, filePath, exportPath sql.NullString
		var isSaveReport sql.NullInt64
		var stimFreq, stimCount, stimTime, intervalTime sql.NullFloat64

		err := rows.Scan(&c.ID, &c.PageSamplingRate, &org, &subOrg,
			&filePath, &exportPath, &isSaveReport,
			&stimFreq, &stimCount, &stimTime, &intervalTime)
		if err != nil {
			log.Fatal("❌ 扫描 config 行失败:", err)
		}

		if org.Valid {
			c.Organization = &org.String
		}
		if subOrg.Valid {
			c.SubOrganization = &subOrg.String
		}
		if filePath.Valid {
			c.FilePath = &filePath.String
		}
		if exportPath.Valid {
			c.ExportPath = &exportPath.String
		}
		if isSaveReport.Valid {
			val := int(isSaveReport.Int64)
			c.IsSaveReport = &val
		}
		if stimFreq.Valid {
			c.StimFreq = &stimFreq.Float64
		}
		if stimCount.Valid {
			c.StimCount = &stimCount.Float64
		}
		if stimTime.Valid {
			c.StimTime = &stimTime.Float64
		}
		if intervalTime.Valid {
			c.IntervalTime = &intervalTime.Float64
		}

		records = append(records, c)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 config 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  config 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 config 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_config (
			page_sampling_rate, organization, sub_organization,
			file_path, export_path, is_save_report,
			stim_freq, stim_count, stim_time, interval_time
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 config 插入语句失败:", err)
	}
	defer stmt.Close()

	for _, r := range records {
		_, err := stmt.Exec(
			r.PageSamplingRate,
			r.Organization, r.SubOrganization,
			r.FilePath, r.ExportPath,
			r.IsSaveReport,
			r.StimFreq, r.StimCount, r.StimTime, r.IntervalTime,
		)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 config 失败 (原 id=%s): %v", r.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 config 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 config 记录\n", len(records))
}
