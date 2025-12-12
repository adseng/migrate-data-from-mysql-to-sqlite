// path.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type Path struct {
	ID              string
	LaserCapID      string
	Channel         int
	ReceiveChannel  int
	SendModuleID    int
	SendMB          int
	SendDB          int
	ReceiveModuleID int
	ReceiveMB       int
	ReceiveDB       int
	Freq690         float64
	Freq830         float64
}

func MigratePath(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 path 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, laser_cap_id, channel, receive_channel,
		       send_module_id, send_mb, send_db,
		       receive_module_id, receive_mb, receive_db,
		       freq690, freq830
		FROM path`)
	if err != nil {
		log.Fatal("❌ 查询 path 失败:", err)
	}
	defer rows.Close()

	var records []Path
	for rows.Next() {
		var r Path
		err := rows.Scan(&r.ID, &r.LaserCapID, &r.Channel, &r.ReceiveChannel,
			&r.SendModuleID, &r.SendMB, &r.SendDB,
			&r.ReceiveModuleID, &r.ReceiveMB, &r.ReceiveDB,
			&r.Freq690, &r.Freq830)
		if err != nil {
			log.Fatal("❌ 扫描 path 失败:", err)
		}
		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 path 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  path 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 path 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_path (
			laser_cap_id, channel, receive_channel,
			send_module_id, send_mb, send_db,
			receive_module_id, receive_mb, receive_db,
			freq690, freq830
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 path 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		// laser_cap_id 是 varchar(32) → INTEGER，有风险
		_, err := stmt.Exec(
			rec.LaserCapID, rec.Channel, rec.ReceiveChannel,
			rec.SendModuleID, rec.SendMB, rec.SendDB,
			rec.ReceiveModuleID, rec.ReceiveMB, rec.ReceiveDB,
			rec.Freq690, rec.Freq830,
		)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 path 失败 (laser_cap_id=%s): %v", rec.LaserCapID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 path 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 path 记录\n", len(records))
}
