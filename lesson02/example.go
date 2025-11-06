package lesson02

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string
	Age      int
	Birthday time.Time
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	u.Name = u.Name + "_12123"
	return
}

type CreditCard struct {
	gorm.Model
	Number     string
	BankUserID uint
	BankUser   BankUser `gorm:"foreignKey:BankUserID"` // 这里定义关联
}

type BankUser struct {
	gorm.Model
	Name       string
	CreditCard *CreditCard // 明确指定外键
}

func Run(db *gorm.DB) {
	db.AutoMigrate(&User{})
	db.AutoMigrate(&BankUser{})
	db.AutoMigrate(&CreditCard{})

	//
	//users := []*User{
	//	{Name: "Jinzhu", Age: 18, Birthday: time.Now()},
	//	{Name: "Jackson", Age: 19, Birthday: time.Now()},
	//}
	//// Create a single record
	//result := db.Create(&users)
	//fmt.Println(users[0].ID) // 正确的插入后的 ID
	//fmt.Println(result.RowsAffected)
	//fmt.Println(user.ID)
	//fmt.Println(result.Error)
	//fmt.Println(result.RowsAffected)

	//db.Create(&BankUser{
	//	Name:       "jinzhu",
	//	CreditCard: &CreditCard{Number: "411111111111"},
	//})

	//user := User{Name: "Jinzhu", Age: 18, Birthday: time.Now()}
	//db.Clauses(clause.OnConflict{DoNothing: true}).Create(&user)
	//user := User{Name: "Jinzhu", Age: 20, Birthday: time.Now()}
	//user.ID = 11
	//db.Clauses(clause.OnConflict{
	//	Columns:   []clause.Column{{Name: "name"}},
	//	DoUpdates: clause.AssignmentColumns([]string{"age"}),
	//}).Create(&user)

	var user []User
	//db.Debug().Find(&user)
	//for i := 0; i < len(user); i++ {
	//	userOne := user[i]
	//	userOne.ID = uint(user[i].ID)
	//	userOne.Name = user[i].Name
	//	fmt.Println(userOne.ID)
	//}
	//err := db.Debug().Take(&user).Error
	err1 := db.Debug().First(&user).Error
	if err1 != nil {
		panic(err1)
	}

	// user.ID = 1
	// db.Debug().First(&user, []int{1, 2, 3})

	// var users []User
	// db.Debug().Find(&users)

	//var user User
	//user.ID = 1
	//db.Debug().First(&user, "name = ?", "123123")

}
