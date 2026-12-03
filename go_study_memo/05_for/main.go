package main

import (
	"fmt"
)

func main() {
	var age int
	var sex string
	fmt.Print("Enter your age:")
	fmt.Scan(&age)
	fmt.Println("Your age is:", age)
	fmt.Print("Enter your sex:")
	fmt.Scan(&sex)
	fmt.Println("Your sex is:", sex)

	if age >= 18 {
		if sex == "male" {
			fmt.Println("You are an adult male.")
		} else {
			fmt.Println("You are an adult female.")
		}
	} else {
		fmt.Println("You are a minor.")
	}
}
