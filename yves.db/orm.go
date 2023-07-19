package main

import (
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/jinzhu/gorm"
)

type Model struct {
	Title   string `gorm: "column: title"`
	Context string
	Comment string `gorm: "column: comment"`
	gorm.Model
}

func (Model) TableName() string {
	return "article"
}

type Task struct {
	Id   string `gorm:"primary_key"`
	Name string
}

func (Task) TableName() string {
	return "task"
}

func (model *Model) BeforeCreate(scope *gorm.Scope) error {
	scope.SetColumn("Comment", uuid.New())
	fmt.Printf("BeforeCreate: %v\n", uuid.New())
	return nil
}

func main() {
	dsn := "root:ej3Ha1Xu@(10.202.244.23:32306)/test"
	//db, err := gorm.Open("mysql", "user:password@/dbname?charset=utf8&parseTime=True&loc=Local")
	db, err := gorm.Open("mysql", dsn)
	if err != nil {
		panic("failed to connect database")
	}
	defer db.Close()
	// 如果设置禁用表名复数形式属性为 true，`User` 的表名将是 `user`
	db.SingularTable(true)
	db.LogMode(true)

	//自动检查 Product 结构是否变化，变化则进行迁移
	db.AutoMigrate(&Model{})

	//db.Create(&Model{Title: "文章8", Context: "内容8"})

	db.Create(&Task{Id: "1", Name: "test-name"})
	fmt.Println("====================================")

	// var model1 Model
	// db.First(&model1, 2)
	// fmt.Printf("model1 : %v\n", model1)

	// db.Model(&model1).Update("Title", "222title")
	// db.First(&model1, 2)
	// fmt.Printf("model1 : %v\n", model1)

	// db.Delete(&model1)
	// db.First(&model1, 2)

	// fmt.Printf("model1 : %v\n", model1)

}
