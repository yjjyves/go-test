package main

import (
	"fmt"
	"log"
	"net/rpc"
)

type Params struct {
	Height, Weight int
}

func main() {
	Rect_call()
}

// 调用服务端
func Rect_call() {
	conn, err := rpc.DialHTTP("tcp", ":8081")
	if err != nil {
		//log.Fatalln()函数输出一条会触发fatal的日志，并终止程序的执行
		log.Fatalln(err)
	}
	ret := 0

	err2 := conn.Call("Rect.Area", Params{100, 90}, &ret)
	if err2 != nil {
		//log.Fatalln()函数输出一条会触发fatal的日志，并终止程序的执行
		log.Fatalln(err2)
	}
	fmt.Println("面积：", ret)

	err3 := conn.Call("Rect.Perimeter", Params{Height: 100, Weight: 90}, &ret)
	if err3 != nil {
		//log.Fatalln()函数输出一条会触发fatal的日志，并终止程序的执行
		log.Fatalln(err3)
	}
	fmt.Println("周长", ret)
}
