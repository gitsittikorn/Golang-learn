package main

import "fmt"

func main() {

	var courseName []string
	courseName = []string{"Java", "Python"}
	fmt.Println("1. courseName : ", courseName)

	courseName = append(courseName, "C", "Go", "C#", "HTML", "JaVa")
	fmt.Println("2. courseName : ", courseName)

	courseWeb := courseName[4:7]
	fmt.Println("3. courseWeb  : ", courseWeb)

	courseWeb = courseName[:4]
	fmt.Println("4. courseWeb  : ", courseWeb)
}
