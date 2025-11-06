package main

import "grom/ModelDefinition"

type Parent struct {
	ID   int `gorm:"primary_key"`
	Name string
}

type Child struct {
	Parent
	Age int
}

//func InitDB(dst ...interface{}) *gorm.DB {
//	dsn := "user:pass@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local"
//	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
//	if err != nil {
//		panic(err)
//	}
//
//	db.AutoMigrate(dst...)
//
//	return db
//}

func main() {
	//db, err := gorm.Open(mysql.Open("root:123456@tcp(127.0.0.1:3306)/go?charset=utf8mb4&parseTime=True&loc=Local"))
	//if err != nil {
	//	panic(err)
	//	panic(db)
	//
	//}

	//lesson01.Run(db)
	//lesson02.Run(db)
	//lesson03.Run(db)
	//lesson03_01.Run(db)
	//less0n04.RunHook(db)
	// lesson03_04.Run(db)
	// lesson04.Run(db)
	//InitDB(&Parent{}, &Child{})

	//SQL.Run(db)
	//sqlx.SqxRun()
	//sqlx.Sqx2Run()
	ModelDefinition.Mode1Run()
	//ModelDefinition.Mode2Run()
}
