package main

import (
	"fmt"
	"time"
)

func main() {

	//Loop:
	for i := 0; i < 100; i++ {
		if i%10 == 0 {
			fmt.Println("break ", i)
			//break Loop
			continue
		}
		time.Sleep(time.Second)
		fmt.Println("for...........", i)
	}

	fmt.Println("finish!")
}
