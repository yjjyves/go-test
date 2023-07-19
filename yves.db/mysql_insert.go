package main

import (
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

var Db *sqlx.DB

func InitDB() (err error) {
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
	err := InitDB() // 调用输出化数据库的函数
	if err != nil {
		fmt.Printf("初始化失败！,err:%v\n", err)
		return
	} else {
		fmt.Printf("初始化成功")
	}

	r, err := Db.Exec("insert into user_info(username,mobile) values(?,?)", "yjjyves01", "17601170337")
	if err != nil {
		fmt.Println("插入失败: ", err)
		return
	}

	id, err := r.LastInsertId()
	if err != nil {
		fmt.Println("exec failed, ", err)
		return
	}
	fmt.Println("insert succ:", id)
	fmt.Println("执行完毕~")

}
