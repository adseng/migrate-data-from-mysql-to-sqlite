// product_info.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type ProductInfo struct {
	ID                  string
	Type                int
	Name                string
	AuthorityID         *string
	IsCurrent           int
	CurrentSamplingRate int
}

func MigrateProductInfo(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 product_info 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, type, name, authority_id, is_current, current_sampling_rate
		FROM product_info`)
	if err != nil {
		log.Fatal("❌ 查询 product_info 失败:", err)
	}
	defer rows.Close()

	var records []ProductInfo
	for rows.Next() {
		var r ProductInfo
		var authorityID sql.NullString
		err := rows.Scan(&r.ID, &r.Type, &r.Name, &authorityID, &r.IsCurrent, &r.CurrentSamplingRate)
		if err != nil {
			log.Fatal("❌ 扫描 product_info 失败:", err)
		}
		if authorityID.Valid {
			r.AuthorityID = &authorityID.String
		}
		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 product_info 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  product_info 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 product_info 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_product_info (type, name, authority_id, is_current, current_sampling_rate)
		VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 product_info 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		_, err := stmt.Exec(rec.Type, rec.Name, rec.AuthorityID, rec.IsCurrent, rec.CurrentSamplingRate)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 product_info 失败 (id=%s): %v", rec.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 product_info 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 product_info 记录\n", len(records))
}
