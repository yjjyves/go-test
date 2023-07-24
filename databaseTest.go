package main

import (
	"fmt"
	"strconv"
	"time"
)

func main() {
	start := time.Now()
	uid := "241283550740148224"

	uid_length := len(uid)

	fmt.Println("uid_length ", uid_length)

	s := uid[uid_length-8 : uid_length-6]

	table, _ := strconv.Atoi(s)

	table = table % 32

	s1 := uid[uid_length-7 : uid_length-5]
	dataBase, _ := strconv.Atoi(s1)

	dataBase = dataBase % 4

	fmt.Printf("dataBase: %v, table : %v", dataBase, table)
	fmt.Println()
	fmt.Println("耗时: ", time.Since(start))
}
