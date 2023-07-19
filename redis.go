package main

import (
	"fmt"
	"time"

	"github.com/garyburd/redigo/redis"
)

func main() {
	c, err := redis.Dial("tcp", "106.52.131.161:6379")
	if err != nil {
		fmt.Println("conn redis failed", err)
		return
	}

	fmt.Println("redis conn success")

	defer c.Close()

	_, err = c.Do("Set", "yjj", 17607170337)
	if err != nil {
		fmt.Println("redis set failed", err)
		return
	}

	r, err := redis.Int(c.Do("Get", "yjj"))
	if err != nil {
		fmt.Println("redis get failed", err)
		return
	}

	fmt.Printf("get yjj: %v ", r)

	fmt.Println("================================")

	_, err = c.Do("MSet", "yjj_2", 18665338368, "yjj_110", 110)
	if err != nil {
		fmt.Println("redis mset failed", err)
		return
	}

	mr, err := redis.Ints(c.Do("Mget", "yjj", "yjj_2", "yjj_110"))
	if err != nil {
		fmt.Println("redis mget failed", err)
		return
	}

	for _, values := range mr {
		fmt.Println(values)
	}

	fmt.Println("================================")
	_, err = c.Do("expire", "yjj_2", 110)
	if err != nil {
		fmt.Println("redis expire set failed", err)
		return
	}

	time.Sleep(110 * time.Second)

	getR, err := redis.Int(c.Do("Get", "yjj_2"))
	if err != nil {
		fmt.Println("redis get expire failed", err)
		return
	}
	fmt.Println(getR)

}
