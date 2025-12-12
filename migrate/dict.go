// dict.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type Dict struct {
	ID          string
	Code        string
	Name        string
	Description *string
	CreateTime  string
	UpdateTime  *string
}

func MigrateDict(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 dict 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, code, name, description, create_time, update_time
		FROM dict`)
	if err != nil {
		log.Fatal("❌ 查询 dict 失败:", err)
	}
	defer rows.Close()

	var records []Dict
	for rows.Next() {
		var r Dict
		var desc, updateTime sql.NullString
		err := rows.Scan(&r.ID, &r.Code, &r.Name, &desc, &r.CreateTime, &updateTime)
		if err != nil {
			log.Fatal("❌ 扫描 dict 失败:", err)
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
		log.Fatal("❌ 遍历 dict 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  dict 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 dict 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_dict (code, name, description, create_time, update_time)
		VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 dict 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		_, err := stmt.Exec(rec.Code, rec.Name, rec.Description, rec.CreateTime, rec.UpdateTime)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 dict 失败 (id=%s): %v", rec.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 dict 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 dict 记录\n", len(records))
}
