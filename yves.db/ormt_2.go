package main

import (
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jinzhu/gorm"
)

type Article struct {
	Title   string `gorm: "column: title"`
	Context string
	gorm.Model
}

func main() {
	// db, err := gorm.Open("mysql", "user:password@/dbname?charset=utf8&parseTime=True&loc=Local")
	db, err := gorm.Open("mysql", "root:root@tcp(106.52.131.161:3306)/yjjyves")
	if err != nil {
		panic("failed to connect database")
	}
	defer db.Close()
	db.SingularTable(true)
	db.LogMode(true)

	db.SetLogger(log.New(os.Stdout, "\r\n", 0))

	model1 := Article{Title: "title5", Context: "context5"}
	result := db.NewRecord(&model1)
	fmt.Printf("result: %v\n", result)
	fmt.Printf("model1: %v\n", &model1)

	var model2 Article
	db.Table("article").Where("id = ?", 1).Find(&model2)
	fmt.Printf("model2: %v\n", model2)
	result = db.NewRecord(&model2)
	fmt.Printf("result: %v\n", result)

	// db.Create(&model1)
	// result = db.NewRecord(&model1)
	// fmt.Printf("result: %v\n", result)
}
