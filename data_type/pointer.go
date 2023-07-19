package main

import (
	"fmt"
	"reflect"
)

func main() {

	var ptr *int
	fmt.Println("=======", ptr)

	a := 10
	ptr = &a
	fmt.Println("=======", ptr)
	fmt.Println("=======", reflect.TypeOf(ptr))
	fmt.Println("=======", *ptr)

}
