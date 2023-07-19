package main

import (
	"bufio"
	"fmt"
	"net"
)

func process(conn net.Conn) {
	defer conn.Close()
	for {
		reader := bufio.NewReader(conn)
		var buf [128]byte
		n, err := reader.Read(buf[:]) // 读取数据
		if err != nil {
			fmt.Println("read from client faild, err", err)
			break
		}
		recvStr := string(buf[:n])
		fmt.Println("收到client端发来的数据： ", recvStr)
		conn.Write([]byte(recvStr)) // 发送数据
	}

}

func main() {
	//1.监听端口
	//2.接收客户端请求建立链接
	//3.创建goroutine处理链接

	listen, err := net.Listen("tcp", "127.0.0.1:20000")
	if err != nil {
		fmt.Println("listen faild, err", err)
		return
	}
	for {
		conn, err := listen.Accept()
		if err != nil {
			fmt.Println("accept faild, err", err)
			continue
		}
		go process(conn)
	}

}
