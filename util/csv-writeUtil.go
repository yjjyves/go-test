package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

func main() {
	// 创建一个CSV文件
	file, err := os.Create("data.csv")
	if err != nil {
		fmt.Println("无法创建文件:", err)
		return
	}
	defer file.Close()

	// 创建一个CSV Writer
	writer := csv.NewWriter(file)

	// 写入数据
	data := [][]string{
		{"Name", "Age", "City"},
		{"John Doe", "30", "New York"},
		{"Jane Smith", "25", "London"},
	}

	for _, row := range data {
		err := writer.Write(row)
		if err != nil {
			fmt.Println("写入CSV文件失败:", err)
			return
		}
	}

	// 刷新缓冲区并将数据写入文件
	writer.Flush()

	// 检查是否有错误发生
	err = writer.Error()
	if err != nil {
		fmt.Println("写入CSV文件失败:", err)
		return
	}

	fmt.Println("CSV文件写入成功")
}
