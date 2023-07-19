package main

import "fmt"
import "strconv"

func main() {
    v1 := "100"
    v2 := string(v1)
    v3, _ := strconv.Atoi(v1)
    v4 := string(v3)

    fmt.Println("Hello World!!!!~~~" + v2)
    fmt.Println("Hello World!!!!~~~" + v4)

    // 先定义一个数组
    months := [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

    // 基于数组创建切片
    q2 := months[3:6]    // 第二季度
    summer := months[5:8]  // 夏季

    fmt.Println(q2)
    fmt.Println(summer)  

    

}