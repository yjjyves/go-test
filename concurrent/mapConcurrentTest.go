package main

import (
	"fmt"
	"strconv"
	"sync"
)

var m = make(map[string]int)

func get(key string) int {
	defer func() {
		if err := recover(); err != nil {
			fmt.Println("get map exception")
		}
	}()
	return m[key]
}

func set(key string, value int) {
	defer func() {
		if err := recover(); err != nil {
			fmt.Println("set map exception")
		}
	}()
	m[key] = value
}

func main() {
	wg := sync.WaitGroup{}
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(n int) {
			defer func() {
				if err := recover(); err != nil {
					fmt.Println("map exception", err)
				}
			}()
			key := strconv.Itoa(n)
			//set(key, n) todo 非线程安全????
			fmt.Printf("k=:%v,v:=%v\n", key, get(key))
			wg.Done()
		}(i)
	}
	wg.Wait()
	fmt.Println("======================")

	for k, v := range m {
		fmt.Println("k ", k, " v ", v)
	}
}
