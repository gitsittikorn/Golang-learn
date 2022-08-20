package main

import "fmt"

var productName [4]string
var price [4]float32

func main() {
	productName[0] = "Macbook"
	productName[1] = "iPad"
	productName[2] = "Iphone"
	productName[3] = "Airpod"

	price_shot := [4]float32{4000, 3000, 2000, 2000}

	fmt.Println(productName)
	fmt.Println(price)
	fmt.Println(price_shot)

}
