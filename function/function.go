package main

import "fmt"

func hello() {
	fmt.Println("Hello")
}

func plus(value1 int, value2 int) {
	result1 := value1 + value2
	fmt.Println("result 1 : ", result1)
}

func plus2(value1 int, value2 int) int {
	result := value1 + value2
	return result
}

func plus3value(value1, value2, value3 int) int {
	return value1 + value2 + value3
}

func main() {
	hello()
	plus(1, 2)
	result2 := plus2(2, 4)
	result3 := plus3value(2, 4, 6)

	fmt.Println("result 2 : ", result2)
	fmt.Println("result 3 : ", result3)
}
