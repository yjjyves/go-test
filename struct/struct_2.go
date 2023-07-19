package main

import "fmt"

type Animal struct {
	Name string
}

func (a Animal) Call() string {
	return "动物的叫声..."
}

func (a Animal) FavorFood() string {
	return "爱吃的食物..."
}

func (a Animal) GetName() string {
	return a.Name
}

type Dog struct {
	Animal
}

func (d Dog) FavorFood() string {
	return "骨头"
}

func (d Dog) Call() string {
	return "汪汪汪"
}

func main() {
	animal := Animal{"中华田园犬"}
	dog := Dog{animal}

	// fmt.Println(dog.GetName())
	// fmt.Println(dog.Call())
	// fmt.Println(dog.FavorFood())

	fmt.Print(dog.Animal.Call())
	fmt.Println(dog.Call())
	fmt.Print(dog.Animal.FavorFood())
	fmt.Println(dog.FavorFood())
}
