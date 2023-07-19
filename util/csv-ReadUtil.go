package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

func main() {
	// 打开CSV文件
	file, err := os.Open("/Users/yjjyves/c_sub_task_202307051618.csv")
	if err != nil {
		fmt.Println("无法打开文件:", err)
		return
	}
	defer file.Close()

	// 创建一个CSV Reader
	reader := csv.NewReader(file)

	// 跳过第一行（标题行）
	_, err = reader.Read()
	if err != nil {
		fmt.Println("读取CSV文件失败:", err)
		return
	}

	// 读取CSV文件中的所有记录
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("读取CSV文件失败:", err)
		return
	}

	// 遍历每一条记录
	for _, row := range records {
		// 打印每个字段的值
		for index, field := range row {
			fmt.Print(" cell ", index)
			fmt.Printf(" %s", field)
		}
		fmt.Println()
	}
}
