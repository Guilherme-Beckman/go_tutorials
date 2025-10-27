package main

import "fmt"

type person struct {
	name string
	age  uint8
}

func initPerson() person {
	m := person{name: "noname", age: 50}

	return m
}

func main() {
	fmt.Println(initPerson())
	fmt.Printf("endereco de pessoa qui em main -->: %p", initPersonP())
}

func initPersonP() *person {
	m := person{name: "noname", age: 90}

	fmt.Printf("endereco de pessoa qui em init person -->: %p", &m)
	return &m
}
