package main

import (
	"fmt"
	"sync"
)

var x int64
var wg sync.WaitGroup
var lock sync.Mutex

func add() {
	lock.Lock() // 加锁
	for i := 0; i < 5000; i++ {
		x = x + 1
	}
	lock.Unlock() // 解锁
	wg.Done()
}

func main() {
	wg.Add(2) // 类似于java的cutdownLatch
	go add()
	go add()
	wg.Wait()
	fmt.Println(x)
}
