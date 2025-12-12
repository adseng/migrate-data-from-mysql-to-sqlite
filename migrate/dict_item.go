// dict_item.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type DictItem struct {
	ID         string
	DictID     string
	Name       string
	DictValue  int
	Sort       int
	Status     int
	CreateTime string
	UpdateTime *string
}

func MigrateDictItem(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 dict_item 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, dict_id, name, dict_value, sort, status, create_time, update_time
		FROM dict_item`)
	if err != nil {
		log.Fatal("❌ 查询 dict_item 失败:", err)
	}
	defer rows.Close()

	var records []DictItem
	for rows.Next() {
		var r DictItem
		var updateTime sql.NullString
		err := rows.Scan(&r.ID, &r.DictID, &r.Name, &r.DictValue, &r.Sort, &r.Status, &r.CreateTime, &updateTime)
		if err != nil {
			log.Fatal("❌ 扫描 dict_item 失败:", err)
		}
		if updateTime.Valid {
			r.UpdateTime = &updateTime.String
		}
		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 dict_item 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  dict_item 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 dict_item 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_dict_item (dict_id, name, dict_value, sort, status, create_time, update_time)
		VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 dict_item 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		// dict_id 是 varchar(32) → SQLite INTEGER，同样有风险
		_, err := stmt.Exec(rec.DictID, rec.Name, rec.DictValue, rec.Sort, rec.Status, rec.CreateTime, rec.UpdateTime)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 dict_item 失败 (dict_id=%s): %v", rec.DictID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 dict_item 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 dict_item 记录\n", len(records))
}
