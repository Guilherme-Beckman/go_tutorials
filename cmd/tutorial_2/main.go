package main

import (
	"errors"
	"fmt"
)

func main() {
	printMe("something")
	result, remainder, err := intDivision(6, 8)
	if err != nil {
		fmt.Printf(err.Error())
	} else if remainder == 0 {
		fmt.Println(result, remainder)
	} else {
		printMe("lallal")
	}

	switch {
	case err != nil:
		fmt.Println(err.Error())

	case remainder == 0:
		fmt.Println("no remainder")
	default:
		fmt.Println("lalalal")
	}

	switch remainder {
	case 0:
		printMe("no remainder")
	}
}

func printMe(value string) {
	fmt.Println(value)
}

func intDivision(numerator int32, denominator int32) (int32, int32, error) {
	var err error
	if denominator == 0 {
		err = errors.New("Cannot Divide by Zero")
		return 0, 0, err
	}
	var result int32 = numerator / denominator
	var remainder int32 = numerator % denominator

	return result, remainder, err
}
