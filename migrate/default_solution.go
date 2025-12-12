// default_solution.go
package migrate

import (
	"database/sql"
	"fmt"
	"log"
)

type DefaultSolution struct {
	ID         string
	SolutionID string
	OrderNum   int
	CreateTime string
	UpdateTime *string
}

func MigrateDefaultSolution(mysqlDB *sql.DB, sqliteDB *sql.DB) {
	fmt.Println("\n🔄 开始迁移 default_solution 表...")

	rows, err := mysqlDB.Query(`
		SELECT id, solution_id, order_num, create_time, update_time
		FROM default_solution`)
	if err != nil {
		log.Fatal("❌ 查询 default_solution 失败:", err)
	}
	defer rows.Close()

	var records []DefaultSolution
	for rows.Next() {
		var r DefaultSolution
		var updateTime sql.NullString
		err := rows.Scan(&r.ID, &r.SolutionID, &r.OrderNum, &r.CreateTime, &updateTime)
		if err != nil {
			log.Fatal("❌ 扫描 default_solution 失败:", err)
		}
		if updateTime.Valid {
			r.UpdateTime = &updateTime.String
		}
		records = append(records, r)
	}
	if err = rows.Err(); err != nil {
		log.Fatal("❌ 遍历 default_solution 出错:", err)
	}

	if len(records) == 0 {
		fmt.Println("ℹ️  default_solution 表无数据")
		return
	}

	tx, err := sqliteDB.Begin()
	if err != nil {
		log.Fatal("❌ 开启 default_solution 事务失败:", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO t_default_solution (solution_id, order_num, create_time, update_time)
		VALUES (?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		log.Fatal("❌ 准备 default_solution 插入失败:", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		// 注意：solution_id 是 varchar(32)，但 SQLite 表定义为 INTEGER！
		// 按你的策略：我们仍插入字符串，SQLite 会尝试转整数（可能出错）
		// 但你说“不要改表结构”，所以只能这样
		// 如果实际是 UUID，这里会失败！
		_, err := stmt.Exec(rec.SolutionID, rec.OrderNum, rec.CreateTime, rec.UpdateTime)
		if err != nil {
			tx.Rollback()
			log.Fatalf("❌ 插入 default_solution 失败 (solution_id=%s): %v", rec.SolutionID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("❌ 提交 default_solution 事务失败:", err)
	}

	fmt.Printf("🎉 成功迁移 %d 条 default_solution 记录\n", len(records))
}
