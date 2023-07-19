package main

import "fmt"

func main() {
	slice11 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10} //数组切片
	slice11 = slice11[:len(slice11)-5]              //基于切片创建切片 删除 slice3 尾部 5 个元素
	fmt.Println(slice11, cap(slice11), slice11[4], len(slice11))
	slice11 = slice11[5:] // 删除 slice3 头部 5 个元素
	fmt.Println(slice11, cap(slice11), len(slice11))

	slice12 := slice11[:5]
	fmt.Println("原始的 slice12: ", slice12, cap(slice12))

	// slice13 := slice11[5:len(slice11)]
	// fmt.Println("原始的 slice13: ", slice13)
	fmt.Println("=======================================")

	slice3 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	fmt.Println("原始的slice3: ", slice3)

	slice3 = slice3[:len(slice3)-5] // 删除 slice3 尾部 5 个元素
	fmt.Println("删除尾部slice3 : ", slice3)
	//fmt.Println(len(slice3))

	//slice3 = slice3[5:]  // 删除 slice3 头部 5 个元素
	//fmt.Println(slice3)

	slice4 := slice3[0:10]
	fmt.Println("从slice3创建slice4 : ", slice4)
	fmt.Println("before append slice3 : ", slice3)

	slice3 = append(slice3, 0) // append 函数会重新分配新的内存
	fmt.Println("after append slice3 : ", slice3)

	//slice4[1] = 99

	fmt.Println("slice4", slice4)
	fmt.Println("slice3", slice3)

	fmt.Println("=============================================================")

	slice1 := make([]int, 4)
	fmt.Println("slice1:", slice1)
	slice2 := slice1[1:3]
	fmt.Println("slice2:", slice2, cap(slice2))
	slice1 = append(slice1, 0)
	slice1[1] = 2
	slice2[1] = 6

	fmt.Println("slice1:", slice1)
	fmt.Println("slice2:", slice2)
}
