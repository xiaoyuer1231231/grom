package SQL

import (
	"fmt"

	"gorm.io/gorm"
)

// ：基本CRUD操作
// 假设有一个名为 students 的表，包含字段 id （主键，自增）、 name （学生姓名，字符串类型）、 age （学生年龄，整数类型）、 grade （学生年级，字符串类型）。
//
// 要求 ：
// 编写SQL语句向 students 表中插入一条新记录，学生姓名为 "张三"，年龄为 20，年级为 "三年级"。
//
// 编写SQL语句查询 students 表中所有年龄大于 18 岁的学生信息。编写SQL语句将 students 表中姓名为 "张三" 的学生年级更新为 "四年级"。编写SQL语句删除 students 表中年龄小于 15 岁的学生记录。

// Student 学生模型
type Student struct {
	ID    uint   `gorm:"primaryKey;comment:学生ID"`
	Name  string `gorm:"size:100;not null;comment:学生姓名"`
	Age   int    `gorm:"not null;comment:学生年龄"`
	Grade string `gorm:"size:20;not null;comment:学生年级"`
}

func Run(db *gorm.DB) {
	db.AutoMigrate(&Student{})

	students := []*Student{{Name: "张三", Age: 20, Grade: "三年级"}, {Name: "李四", Age: 15, Grade: "四年级"}}
	result := db.Debug().Create(students)
	fmt.Println(result.RowsAffected)
	var studentList []Student
	db.Debug().Where("age>= ?", 18).Find(&studentList)
	fmt.Println(studentList)

	var student Student
	student.Grade = "四年级"
	resultUpdate := db.Debug().Where("name = ?", "张三").Updates(&student)
	fmt.Println(resultUpdate.RowsAffected)
	var studentDelete Student
	resultDelete := db.Debug().Where("age<= ?", "15").Delete(&studentDelete)
	fmt.Println(resultDelete.RowsAffected)

}
