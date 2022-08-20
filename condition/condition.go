package main

import "fmt"

var myMoney int

func main() {

	fmt.Print("โปรดระบุจำนวนเงิน : ")
	fmt.Scanf("%d", &myMoney)
	fmt.Println("myMoney : ", myMoney)

	if myMoney > 100 {
		fmt.Println("คุณสามารถซื้อกระเป๋าใบนี้ได้")
	} else if myMoney == 50 {
		fmt.Println("คุณสามารถมีเงินซื้อได้พอดี")
	} else {
		fmt.Println("คุณไม่สามารถซื้อกระเป๋าใบนี้ได้")
	}

}
