package main

import "fmt"

func zerovalue(ivalue int) {
	ivalue = 0
}

func zeropointer(jpointer *int) {
	*jpointer = 0
}

func main() {
	i := 1
	fmt.Println("i =", i)
	zerovalue(i)
	fmt.Println("A : i from function zerovalue = ", i)

	j := 1
	zeropointer(&j)
	fmt.Println("j value   from function zeropointer = ", j)
	fmt.Println("j address from function zeropointer = ", &j)
}
