// solution.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type Solution struct {
	ID                  string
	PlanID              string
	CapID               string
	IsShow              int
	Name                string
	Type                *string
	MatlabName          *string
	ApplyGroup          *string
	ApplyDiseaseIntro   *string
	ApplyDiseaseDetails *string
	Notice              *string
	Cite                *string
	Intro               *string
	HardwareType        *string
	Description         *string
	CreateTime          string
	UpdateTime          *string
}

func MigrateSolution(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 solution 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, plan_id, cap_id, is_show, name, type, matlab_name,
		       apply_group, apply_disease_intro, apply_disease_details,
		       notice, cite, intro, hardware_type, description,
		       create_time, update_time
		FROM solution`)
	if err != nil {
		log.Fatal("❌ 查询 solution 失败:", err)
	}
	defer rows.Close()

	var records []Solution
	for rows.Next() {
		var r Solution
		var typ, matlab, group, introD, detailD, notice, cite, intro, hwType, desc, updateTime sql.NullString
		err := rows.Scan(&r.ID, &r.PlanID, &r.CapID, &r.IsShow, &r.Name, &typ, &matlab,
			&group, &introD, &detailD, &notice, &cite, &intro, &hwType, &desc,
			&r.CreateTime, &updateTime)
		if err != nil {
			log.Fatal("❌ 扫描 solution 失败:", err)
		}
		if typ.Valid {
			r.Type = &typ.String
		}
		if matlab.Valid {
			r.MatlabName = &matlab.String
		}
		if group.Valid {
			r.ApplyGroup = &group.String
		}
		if introD.Valid {
			r.ApplyDiseaseIntro = &introD.String
		}
		if detailD.Valid {
			r.ApplyDiseaseDetails = &detailD.String
		}
		if notice.Valid {
			r.Notice = &notice.String
		}
		if cite.Valid {
			r.Cite = &cite.String
		}
		if intro.Valid {
			r.Intro = &intro.String
		}
		if hwType.Valid {
			r.HardwareType = &hwType.String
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
		log.Fatal("❌ 遍历 solution 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  solution 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 solution 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_solution (
			plan_id, cap_id, is_show, name, type, matlab_name,
			apply_group, apply_disease_intro, apply_disease_details,
			notice, cite, intro, hardware_type, description,
			create_time, update_time
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 solution 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		// plan_id, cap_id 是 varchar(32) → INTEGER，有风险
		_, err := stmt.Exec(
			rec.PlanID, rec.CapID, rec.IsShow, rec.Name, rec.Type, rec.MatlabName,
			rec.ApplyGroup, rec.ApplyDiseaseIntro, rec.ApplyDiseaseDetails,
			rec.Notice, rec.Cite, rec.Intro, rec.HardwareType, rec.Description,
			rec.CreateTime, rec.UpdateTime,
		)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 solution 失败 (id=%s): %v", rec.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 solution 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 solution 记录\n", len(records))
}
