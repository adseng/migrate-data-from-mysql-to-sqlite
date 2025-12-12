// laser_cap.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type LaserCap struct {
	ID                 string
	HardwareType       *string
	PlanType           string
	Name               string
	Description        *string
	SumPathNum         int
	Mode               *string
	IsCurrent          int
	SendNum            *int
	ReceiveNum         *int
	ProbeXYZ           *string
	LightConfiguration *string
	OperationProcess   *string
	Notice             *string
	WearWay            *string
	CreateTime         string
	UpdateTime         *string
}

func MigrateLaserCap(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 laser_cap 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, hardware_type, plan_type, name, description, sum_path_num,
		       mode, is_current, send_num, receive_num, probe_XYZ,
		       light_configuration, operation_process, notice, wear_way,
		       create_time, update_time
		FROM laser_cap`)
	if err != nil {
		log.Fatal("❌ 查询 laser_cap 失败:", err)
	}
	defer rows.Close()

	var records []LaserCap
	for rows.Next() {
		var r LaserCap
		var hardwareType, mode, description, probeXYZ, lightConfig, opProc, notice, wearWay sql.NullString
		var sendNum, receiveNum sql.NullInt64
		var updateTime sql.NullString

		err := rows.Scan(&r.ID, &hardwareType, &r.PlanType, &r.Name, &description, &r.SumPathNum,
			&mode, &r.IsCurrent, &sendNum, &receiveNum, &probeXYZ,
			&lightConfig, &opProc, &notice, &wearWay,
			&r.CreateTime, &updateTime)
		if err != nil {
			log.Fatal("❌ 扫描 laser_cap 失败:", err)
		}

		if hardwareType.Valid {
			r.HardwareType = &hardwareType.String
		}
		if description.Valid {
			r.Description = &description.String
		}
		if mode.Valid {
			r.Mode = &mode.String
		}
		if sendNum.Valid {
			val := int(sendNum.Int64)
			r.SendNum = &val
		}
		if receiveNum.Valid {
			val := int(receiveNum.Int64)
			r.ReceiveNum = &val
		}
		if probeXYZ.Valid {
			r.ProbeXYZ = &probeXYZ.String
		}
		if lightConfig.Valid {
			r.LightConfiguration = &lightConfig.String
		}
		if opProc.Valid {
			r.OperationProcess = &opProc.String
		}
		if notice.Valid {
			r.Notice = &notice.String
		}
		if wearWay.Valid {
			r.WearWay = &wearWay.String
		}
		if updateTime.Valid {
			r.UpdateTime = &updateTime.String
		}

		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 laser_cap 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  laser_cap 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 laser_cap 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_laser_cap (
			hardware_type, plan_type, name, description, sum_path_num,
			mode, is_current, send_num, receive_num, probe_XYZ,
			light_configuration, operation_process, notice, wear_way,
			create_time, update_time
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 laser_cap 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		_, err := stmt.Exec(
			rec.HardwareType, rec.PlanType, rec.Name, rec.Description, rec.SumPathNum,
			rec.Mode, rec.IsCurrent, rec.SendNum, rec.ReceiveNum, rec.ProbeXYZ,
			rec.LightConfiguration, rec.OperationProcess, rec.Notice, rec.WearWay,
			rec.CreateTime, rec.UpdateTime,
		)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 laser_cap 失败 (id=%s): %v", rec.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 laser_cap 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 laser_cap 记录\n", len(records))
}
