package main

import (
	"fmt"
	"time"

	"github.com/dubbogo/go-zookeeper/zk"
)

func getConnect(zkList []string) (conn *zk.Conn) {
	conn, _, err := zk.Connect(zkList, 10*time.Second)
	if err != nil {
		fmt.Printf("连接zk失败, %s", err)
		return
	}

	return conn
}

func main() {
	zkList := []string{"10.6.102.37:2181"}
	conn := getConnect(zkList)
	defer conn.Close()
	fmt.Println("获取zk连接成功")

	var flags int32 = 0

	conn.Create("", nil, flags, zk.WorldACL(zk.PermAll))

	time.Sleep(time.Second)

	fmt.Println("======================================")
	zkList = []string{"10.6.102.37:2181"}
	conn = getConnect(zkList)
	defer conn.Close()

	children, _, err := conn.Children("/")
	if err != nil {
		fmt.Printf("获取zk数据失败, %s", err)
		return
	}

	for _, v := range children {
		fmt.Printf("v: %v \n", v)
	}

}
