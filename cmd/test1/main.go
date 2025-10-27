package main

import (
	"fmt"
)

func main() {
	i, j := 42, 90

	p := &i

	fmt.Println("aqui eu to printando o como valor e vai dar um endereco ", p)

	fmt.Println("aqui eu to printando o valor que esse ponteiro ta apontando", *p)

	fmt.Println(j)

	*p = 21

	fmt.Println("aqui eu to printando o valor de i apos modificacao por ponteiro", i)

	fmt.Println("so para testar meus conhecimentos")

	p = &j

	fmt.Println(p)

	fmt.Println(*p)
}
