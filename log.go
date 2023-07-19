package main

import (
	"fmt"
	"log"
)

func main() {
	log.SetFlags(log.Llongfile | log.Lmicroseconds | log.Ldate)
	log.SetPrefix("[log.go]")
	log.Println("这是一条很普通的日志。")

	log.Println("这是一条很普通的日志。")
	v := "很普通的"
	log.Printf("这是一条%s日志。\n", v)
	// log.Fatalln("这是一条会触发fatal的日志。")//log.Fatalln()函数输出一条会触发fatal的日志，并终止程序的执行
	//log.Panicln("这是一条会触发panic的日志。")

	fmt.Println("================")
	n := 12.34
	fmt.Printf("%f\n", n)
	fmt.Printf("%9f\n", n)
	fmt.Printf("%.2f\n", n)
	fmt.Printf("%9.2f\n", n)
	fmt.Printf("%9.f\n", n)
}
