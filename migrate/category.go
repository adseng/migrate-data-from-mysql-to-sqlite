package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

// Category 表示 MySQL 的 category 行（id 会被忽略）
type Category struct {
	ID       string // 仅用于读取，不插入
	Type     *string
	Name     string
	ParentID *string
	Level    int
	Sort     *int
	IsShow   int
}

// MigrateCategory 迁移 category 表，忽略 id，让 SQLite 自动生成自增主键
func MigrateCategory(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 category 表（忽略 id，使用 SQLite 自增主键）...")

	rows, err := mysqlDB.Query(`
		SELECT id, type, name, parent_id, level, sort, is_show
		FROM category`)
	if err != nil {
		log.Fatal("❌ 查询 MySQL category 表失败:", err)
	}
	defer rows.Close()

	var records []Category
	for rows.Next() {
		var c Category
		var typ sql.NullString
		var parentID sql.NullString
		var sort sql.NullInt64

		err := rows.Scan(&c.ID, &typ, &c.Name, &parentID, &c.Level, &sort, &c.IsShow)
		if err != nil {
			log.Fatal("❌ 扫描 category 行失败:", err)
		}

		if typ.Valid {
			c.Type = &typ.String
		}
		if parentID.Valid {
			c.ParentID = &parentID.String
		}
		if sort.Valid {
			val := int(sort.Int64)
			c.Sort = &val
		}

		records = append(records, c)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 category 结果出错:", err)
	}

	fmt.Printf("📥 读取到 %d 条 category 记录\n", len(records))

	if len(records) == 0 {
		fmt.Println("ℹ️  category 表无数据，跳过迁移")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 无法开启 SQLite 事务 (category):", err)
	}

	// 🔥 关键：INSERT 语句中不包含 id 字段！
	stmt, err := tx.Prepare(`
		INSERT INTO t_category (type, name, parent_id, level, sort, is_show)
		VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 t_category 插入语句失败:", err)
	}
	defer stmt.Close()

	for _, r := range records {
		_, err := stmt.Exec(r.Type, r.Name, r.ParentID, r.Level, r.Sort, r.IsShow)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 t_category 失败 (原 id=%s): %v", r.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 category 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条记录到 t_category（使用 SQLite 自增 id）\n", len(records))
}
