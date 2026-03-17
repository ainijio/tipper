package main

import (
	"fmt"
)

func main() {
	bill := getBillAmount()
	tip := getTipAmount()
	people := getPeopleAmount()
	if people <= 0 {
		fmt.Println("Error: people must be at least 1")
		return
	}
	fmt.Printf("Each person owes $%.2f\n", splitBill(bill, tip, people))
}

func scan() (value float64) {
	_, err := fmt.Scan(&value)
	if err != nil {
		fmt.Println("Error: ", err)
		return 0
	}

	return value
}

func getBillAmount() float64 {
	fmt.Println("Enter a bill amount: ")
	return scan()
}

func getTipAmount() float64 {
	fmt.Println("Enter a tip amount in %: ")
	return scan()
}

func getPeopleAmount() int {
	fmt.Println("Enter people amount: ")
	var value int
	fmt.Scan(&value)
	return value
}

func splitBill(bill float64, tip float64, people int) float64 {
	tip = (tip * bill) / 100
	bill += tip

	result := bill / float64(people)
	return result
}
