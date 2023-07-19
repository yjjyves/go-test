package main

import (
	"fmt"
	"log"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, err := excelize.OpenFile("/Users/yjjyves/c_sub_task_202307051618.csv")
	if err != nil {
		log.Fatal(err)
	}

	// 读取指定单元格的值
	cellValue, err := f.GetCellValue("sheet", "A1")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("A1单元格的值:", cellValue)

	// 读取整个工作表的数据
	rows, err := f.GetRows("Sheet1")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("工作表的数据:")
	for _, row := range rows {
		for index, colCell := range row {

			fmt.Printf("%s\t", colCell)

		}
		fmt.Println()
	}
}
