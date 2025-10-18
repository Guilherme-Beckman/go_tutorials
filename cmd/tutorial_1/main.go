package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	fmt.Println("Hello World")

	var intNum int16 = 32767
	fmt.Println(intNum)

	var floatNum float64
	fmt.Println(floatNum)

	var floatNum32 float32 = 33.22
	var intNum32 int32 = 12

	var result float32 = floatNum32 * float32(intNum32)
	fmt.Println(result)

	var intNum1 int32 = 11
	var intNum2 int32 = 67

	fmt.Println(intNum1 / intNum2)
	fmt.Println(intNum1 % intNum2)

	var myString string = "Hello World"
	fmt.Println(myString)

	fmt.Println(len(myString))

	fmt.Println(utf8.RuneCountInString("ççç"))

	myVar := "text"
	fmt.Println(myVar)

	var1, var2 := 1, 2

	fmt.Println(var1 + var2)

	const myConst string = "const value"
}
