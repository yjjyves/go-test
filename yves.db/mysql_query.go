package main

import (
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

type Person struct {
	Id       int    `db:"id"`
	Username string `db:"username"`
	Mobile   string `db:"mobile"`
}

var Db *sqlx.DB

func initDB() (err error) {
	//dsn := "root:123456@tcp(127.0.0.1:3306)/go_db?charset=utf8mb4&parseTime=True"
	// 不会校验账号密码是否正确
	// 注意！！！这里不要使用:=，我们是给全局变量赋值，然后在main函数中使用全局变量db
	database, err := sqlx.Open("mysql", "root:root@tcp(106.52.131.161:3306)/yjjyves")
	if err != nil {
		return err
	}
	// 尝试与数据库建立连接（校验dsn是否正确）
	err = database.Ping()
	if err != nil {
		return err
	}
	Db = database
	return nil
}

func main() {
	err := initDB() // 调用输出化数据库的函数
	if err != nil {
		fmt.Printf("初始化失败！,err:%v\n", err)
		return
	} else {
		fmt.Printf("初始化成功")
	}
	var person []Person
	err = Db.Select(&person, "select id, username,mobile from user_info where id < ?", 255)
	defer Db.Close()
	if err != nil {
		fmt.Println("exec failed, ", err)
		return
	}
	for _, v := range person {
		fmt.Println("select succ:", v)
	}

}
