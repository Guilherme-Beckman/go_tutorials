package main

import "fmt"

func main() {
	a := 4
	// passando um endereco e nao um valor
	squareAdd(&a)
	fmt.Println(a)
}

func squareAdd(p *int) {
	*p *= *p
}
