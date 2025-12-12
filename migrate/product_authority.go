// product_authority.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type ProductAuthority struct {
	ID          string
	Type        int
	Name        string
	Subtype     int
	SubtypeName *string
}

func MigrateProductAuthority(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 product_authority 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, type, name, subtype, subtype_name
		FROM product_authority`)
	if err != nil {
		log.Fatal("❌ 查询 product_authority 失败:", err)
	}
	defer rows.Close()

	var records []ProductAuthority
	for rows.Next() {
		var r ProductAuthority
		var subtypeName sql.NullString
		err := rows.Scan(&r.ID, &r.Type, &r.Name, &r.Subtype, &subtypeName)
		if err != nil {
			log.Fatal("❌ 扫描 product_authority 失败:", err)
		}
		if subtypeName.Valid {
			r.SubtypeName = &subtypeName.String
		}
		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 product_authority 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  product_authority 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 product_authority 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_product_authority (type, name, subtype, subtype_name)
		VALUES (?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 product_authority 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		_, err := stmt.Exec(rec.Type, rec.Name, rec.Subtype, rec.SubtypeName)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 product_authority 失败 (id=%s): %v", rec.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 product_authority 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 product_authority 记录\n", len(records))
}
