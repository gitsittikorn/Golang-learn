package main

import "fmt"

var product = make(map[string]float64)

func main() {

	fmt.Println("product : ", product)

	//add
	product["Macbook"] = 40000
	fmt.Println("1 product : ", product)

	product["iPad"] = 30000
	fmt.Println("2 product : ", product)

	product["iPhone"] = 35000
	fmt.Println("3 product : ", product)

	//delete
	delete(product, "iPad")
	fmt.Println("4 product : ", product)

	//update
	product["iPhone"] = 25000
	fmt.Println("5 product : ", product)

	value1 := product["iPhone"]
	fmt.Println("6 value1  : ", value1)

	courseName := map[string]string{"101": "Java", "102": "Python"}
	fmt.Println("7 courseName  : ", courseName)
}
