package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

// BrainArea 表示 MySQL 的 brain_area 行
type BrainArea struct {
	ID           string
	LaserCapID   string
	Name         string
	Abbreviation string
	Channel      string
	Type         string
	Description  *string
	CreateTime   string
	UpdateTime   *string
}

// MigrateBrainArea 从 MySQL 迁移 brain_area 到 SQLite 的 t_brain_area
func MigrateBrainArea(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 brain_area 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, laser_cap_id, name, abbreviation, channel, type, description, create_time, update_time
		FROM brain_area`)
	if err != nil {
		log.Fatal("❌ 查询 MySQL brain_area 表失败:", err)
	}
	defer rows.Close()

	var records []BrainArea
	for rows.Next() {
		var ba BrainArea
		var desc sql.NullString
		var updateTime sql.NullTime

		err := rows.Scan(
			&ba.ID, &ba.LaserCapID, &ba.Name, &ba.Abbreviation, &ba.Channel, &ba.Type,
			&desc, &ba.CreateTime, &updateTime,
		)
		if err != nil {
			log.Fatal("❌ 扫描 brain_area 行失败:", err)
		}

		if desc.Valid {
			ba.Description = &desc.String
		}
		if updateTime.Valid {
			str := updateTime.Time.Format("2006-01-02 15:04:05")
			ba.UpdateTime = &str
		}

		records = append(records, ba)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 brain_area 结果出错:", err)
	}

	fmt.Printf("📥 读取到 %d 条 brain_area 记录\n", len(records))

	if len(records) == 0 {
		fmt.Println("ℹ️  brain_area 表无数据，跳过迁移")
		return
	}

	// 开启事务
	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 无法开启 SQLite 事务 (brain_area):", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_brain_area (laser_cap_id, name, abbreviation, channel, type, description, create_time, update_time)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 t_brain_area 插入语句失败:", err)
	}
	defer stmt.Close()

	for _, r := range records {
		_, err := stmt.Exec(
			r.LaserCapID, r.Name, r.Abbreviation, r.Channel, r.Type,
			r.Description, r.CreateTime, r.UpdateTime,
		)
		if err != nil {
			tx.Rollback()
			log.Fatal("❌ 插入 t_brain_area 失败:", err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 brain_area 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条记录到 t_brain_area\n", len(records))
}
