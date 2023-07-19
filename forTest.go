package main

import (
	"fmt"
	"time"
)

var exit bool

func main() {

	go func() {
		for {
			time.Sleep(time.Second)
			if exit {
				break
			}
			fmt.Println("for ...........")
		}
		fmt.Println("exit!")
	}()

	time.Sleep(5 * time.Second)
	exit = true
	fmt.Println("waite ...........")
	time.Sleep(5 * time.Second)
	fmt.Println("finish!")
}
