package sqlx

import (
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

// 题目2：实现类型安全映射
// 假设有一个 books 表，包含字段 id 、 title 、 author 、 price 。
//
// 要求 ：
// 定义一个 Book 结构体，包含与 books 表对应的字段。
//
// 编写Go代码，使用Sqlx执行一个复杂的查询，例如查询价格大于 50 元的书籍，并将结果映射到 Book 结构体切片中，确保类型安全
type Books struct {
	ID     int     `db:"id"`
	Title  string  `db:"title"`
	Author string  `db:"author"`
	Price  float32 `db:"price"`
}

func initDB2() *sqlx.DB {
	dsn := "root:123456@tcp(localhost:3306)/go"
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}
	// 测试连接
	if err := db.Ping(); err != nil {
		log.Fatal("数据库ping失败:", err)
	}
	fmt.Println("数据库连接成功!")
	return db
}
func selectBooks(db *sqlx.DB) []Books {
	var books []Books
	err := db.Select(&books, "select * from books where price>=?", 50)
	if err != nil {
		log.Fatal("查询失败不存在价格大于五十的数据")
	}
	return books
}
func Sqx2Run() {
	db := initDB2()
	Books := selectBooks(db)
	for i, book := range Books {
		fmt.Printf("%d. ID: %d, 书名: %s, 作者: %s, 价格: %.2f\n",
			i+1, book.ID, book.Title, book.Author, book.Price)
	}
}
