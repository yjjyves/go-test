package main

import (
	"fmt"
	"time"
)

func main() {
	// var name string
	// var age int
	// var married bool

	now := time.Now()

	fmt.Println("秒时间戳: ", now.Unix())

	fmt.Println("纳秒时间戳: ", now.UnixNano())

	//fmt.Scan(&name, &age, &married)
	//fmt.Print(name, age, married)

	fmt.Printf("current time:%v\n", now)

	year := now.Year()     //年
	month := now.Month()   //月
	day := now.Day()       //日
	hour := now.Hour()     //小时
	minute := now.Minute() //分钟
	second := now.Second() //秒
	fmt.Printf("%d-%02d-%02d %02d:%02d:%02d\n", year, month, day, hour, minute, second)

	add2Now := now.Add(time.Hour * 2)

	fmt.Println("Sub: ", add2Now.Sub(now).String())

	fmt.Println(now.Format("2006-01-02 15:04:05"))
	fmt.Println(now.Format("2006-01-02 15:04:05.000 Mon Jan"))
	fmt.Println(now.Format("2006-01-02 03:04:05.000 PM Mon Jan"))
	fmt.Println(now.Format("2006/01/02 15:04"))
	fmt.Println(now.Format("15:04 2006/01/02"))
	fmt.Println(now.Format("2006/01/02"))

	// 加载时区
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("================================")

	// 按照指定时区和指定格式解析字符串时间
	timeObj, err := time.ParseInLocation("2006-01-02 15:04:05", "2019-08-04 14:15:20", loc)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("=============timeObj===================")
	fmt.Println("timeObj ", timeObj)
	fmt.Println(timeObj.Sub(now))

}
