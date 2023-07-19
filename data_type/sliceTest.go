package main

import "fmt"

// var months = [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
var months [12]string = [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

func main() {

	firsthalf := months[:6]

	q1 := firsthalf[:3] // 基于 firsthalf 的前 3 个元素构建新切片
	fmt.Println("q1", q1)

	q1 = firsthalf[:9]
	fmt.Println("q1", q1)

	var oldSlice []int = []int{0, 0, 0, 0, 0}
	var oldSlice2 = [5]int{0, 0, 0, 0, 0}
	fmt.Println("oldSlice2", oldSlice2)
	//oldSlice := make([]int, 5)
	fmt.Println("oldSlice", oldSlice, cap(oldSlice))

	newSlice := append(oldSlice, 1, 2, 3)
	fmt.Println("newSlice", newSlice, cap(newSlice))

	newSlice2 := append(oldSlice, newSlice...)
	fmt.Println("newSlice2", newSlice2, cap(newSlice2))

}
