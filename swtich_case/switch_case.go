package main

import "fmt"

var input int

func main() {

	fmt.Print("input : ")
	fmt.Scanf("%d", &input)

	switch input {
	case 1:
		fmt.Println("1")
	case 2:
		fmt.Println("2")
	default:
		fmt.Println("Invalid Value")
	}
}
