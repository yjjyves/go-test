package main

import (
	"fmt"
	"reflect"
)

func reflect_type(flag interface{}) {
	t := reflect.TypeOf(flag)
	fmt.Println("t :", t)
	fmt.Println("t.Name :", t.Name())

	k := t.Kind()
	fmt.Println("k :", k)

	switch k {
	case reflect.Bool:
		fmt.Println("boolean")
	case reflect.Float64:
		fmt.Println("float64")
	}

	v := reflect.ValueOf(flag)
	fmt.Println("v :", v)
	fmt.Println("v :", v.Float())

	v.Elem().SetFloat(6.8)
	fmt.Println("v :", v)

}

// 反射修改值
func reflect_set_value(a interface{}) {
	v := reflect.ValueOf(a)
	k := v.Kind()
	switch k {
	case reflect.Float64:
		// 反射修改值
		v.SetFloat(6.9)
		fmt.Println("a is ", v.Float())
	case reflect.Ptr:
		// Elem()获取地址指向的值
		v.Elem().SetFloat(7.9)
		fmt.Println("case:", v.Elem().Float())
		// 地址
		fmt.Println(v.Pointer())
	}
}

func main() {
	var x float64 = 3.4
	reflect_type(x)

	//reflect_set_value(x)

}
