package sqlx

//题目1：使用SQL扩展库进行查询
//假设你已经使用Sqlx连接到一个数据库，并且有一个 employees 表，包含字段 id 、 name 、 department 、 salary 。
//
//要求 ：
//编写Go代码，使用Sqlx查询 employees 表中所有部门为 "技术部" 的员工信息，并将结果映射到一个自定义的 Employee 结构体切片中。
//
//编写Go代码，使用Sqlx查询 employees 表中工资最高的员工信息，并将结果映射到一个 Employee 结构体中。
import (
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql" // 必须添加这个空白导入
	"github.com/jmoiron/sqlx"
)

type Employees struct {
	ID         int    `db:"id"`
	Name       string `db:"name"`
	Department string `db:"department"`
	Salary     int32  `db:"salary"`
}

func initDB() *sqlx.DB {
	dsn := "root:123456@tcp(localhost:3306)/go?charset=utf8mb4&parseTime=true"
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

func queryAllEmployees(db *sqlx.DB) ([]Employees, error) {
	var employees []Employees

	query := "SELECT id, name, department, salary FROM employees WHERE department = ?"
	err := db.Select(&employees, query, "技术部")
	if err != nil {
		return nil, fmt.Errorf("查询技术部员工失败: %w", err)
	}

	return employees, nil
}
func queryHigh(db *sqlx.DB) (*Employees, error) {
	var employees Employees
	query := "SELECT id, name, department, salary FROM employees order by salary desc limit 1"
	err := db.Get(&employees, query)
	if err != nil {
		return nil, fmt.Errorf("查询技术部员工失败: %w", err)
	}
	return &employees, nil
}
func SqxRun() {
	db := initDB()
	techEmployees, err := queryAllEmployees(db)
	printEmployees(techEmployees, "技术部员工列表")

	// 要求2：查询工资最高的员工
	highestPaid, err := queryHigh(db)
	if err != nil {
		log.Fatal("查询最高工资员工失败:", err)
	}
	fmt.Printf("\n=== 工资最高员工 ===\n")
	fmt.Printf("姓名: %s, 部门: %s, 工资: %.2f\n",
		highestPaid.Name, highestPaid.Department, highestPaid.Salary)
}

// 打印员工信息
func printEmployees(employees []Employees, title string) {
	fmt.Printf("\n=== %s ===\n", title)
	if len(employees) == 0 {
		fmt.Println("没有找到员工信息")
		return
	}

	for i, emp := range employees {
		fmt.Printf("%d. ID: %d, 姓名: %s, 部门: %s, 工资: %.2f\n",
			i+1, emp.ID, emp.Name, emp.Department, emp.Salary)
	}
}
