package main

import "fmt"

func main() {

	var yjjMap map[string]int
	yjjMap = map[string]int{
		"one":   1,
		"two":   2,
		"three": 3,
	}
	fmt.Println(yjjMap)

	for key, value := range yjjMap {
		fmt.Println(key, " :", value)
	}

	invMap := make(map[int]string, 3)
	fmt.Println("invMap", invMap)

}
