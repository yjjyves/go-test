package main

import (
	"fmt"
	"time"
)

func test1(ch chan string) {
	for {
		time.Sleep(3 * time.Second)
		fmt.Println("set test1 ")
		ch <- "test1"

	}
}

func test2(ch chan string) {
	for {
		time.Sleep(1 * time.Second)
		ch <- "test2"
		fmt.Println("set test2 ")
	}
}

func main() {
	chan1 := make(chan string)
	chan2 := make(chan string)

	go test1(chan1)
	go test2(chan2)

	for {
		select {
		case s1 := <-chan1:
			fmt.Println("s1 : ", s1)
		case s2 := <-chan2:
			//fmt.Printf("s2 : ", reflect.TypeOf(s2))
			fmt.Println("s2 : ", s2)
			// default:
			// 	fmt.Printf("over=========")
		}
	}

	// for s1 := range chan1 {
	// 	fmt.Println("s1 : ", s1)
	// 	//fmt.Printf("s2 : ", s2)
	// }

	//time.Sleep(1000 * time.Second)

}
