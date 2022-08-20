package main

import (
	"fmt"
)

var numberInt, numberInt2 int = 1000, 2000
var msg string = "Hello"





func main() {
	numberfloat := 25.4
	fmt.Println("numberInt  : ", numberInt)
	fmt.Println("numberInt2 : ", numberInt2)
	fmt.Println("numberfloat: ", numberfloat)
	fmt.Println("msg 		: ", msg)
	fmt.Println(numberInt + numberInt2)
	fmt.Println(float64(numberInt) + numberfloat)
	fmt.Println("my money = ", numberInt)
}
