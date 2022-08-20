package main

import "fmt"

func hello() {
	fmt.Println("Hello")
}

func plus(value1 int, value2 int) {
	result := value1 + value2
	fmt.Println("result : ", result)
}

func main() {
	hello()
	plus(1, 2)
}
