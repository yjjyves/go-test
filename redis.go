package main

import (
	"fmt"

	"github.com/garyburd/redigo/redis"
)

func main() {
	c, err := redis.Dial("tcp", "10.6.102.37:6379", redis.DialPassword("3CwTg4H6d294X7vCgFMIFUH8S3GZ8J0R"))

	if err != nil {
		fmt.Println("conn redis failed", err)
		return
	}

	fmt.Println("redis conn success")

	defer c.Close()

	_, err = c.Do("del", "applets_cop_user_token:ay170080a58553985OpBI7w395bddb42e4899aed77d86609f59ca8ea")
	if err != nil {
		fmt.Println("redis set failed", err)
		return
	}

	fmt.Println("redis execute success")

	// r, err := redis.Int(c.Do("Get", "yjj"))
	// if err != nil {
	// 	fmt.Println("redis get failed", err)
	// 	return
	// }

	// fmt.Printf("get yjj: %v ", r)

	// fmt.Println("================================")

	// _, err = c.Do("MSet", "yjj_2", 18665338368, "yjj_110", 110)
	// if err != nil {
	// 	fmt.Println("redis mset failed", err)
	// 	return
	// }

	// mr, err := redis.Ints(c.Do("Mget", "yjj", "yjj_2", "yjj_110"))
	// if err != nil {
	// 	fmt.Println("redis mget failed", err)
	// 	return
	// }

	// for _, values := range mr {
	// 	fmt.Println(values)
	// }

	// fmt.Println("================================")
	// _, err = c.Do("expire", "yjj_2", 110)
	// if err != nil {
	// 	fmt.Println("redis expire set failed", err)
	// 	return
	// }

	// time.Sleep(110 * time.Second)

	// getR, err := redis.Int(c.Do("Get", "yjj_2"))
	// if err != nil {
	// 	fmt.Println("redis get expire failed", err)
	// 	return
	// }
	// fmt.Println(getR)

}
