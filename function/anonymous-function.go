package main

import "fmt"

func main(){
	// 1、将匿名函数赋值给变量
	add := func(a, b int) int {
		return a + b
	}

	// 调用匿名函数 add
	fmt.Println(add(1, 2))  

	// 2、定义时直接调用匿名函数
	func(a, b int) {
		fmt.Println(a + b)
	} (1, 2) 

	// 此时返回的是匿名函数
    addFunc := deferAdd(1, 2)
    // 这里才会真正执行加法操作
    fmt.Println(addFunc())


}

// 将函数作为返回值类型
func deferAdd(a, b int) func() int {
	return func() int {
		fmt.Println("执行~")
		return a + b
	}
}