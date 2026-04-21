package main

import "fmt"

func main() {
	var a float64
	var b float64
	var op string

	fmt.Print("Enter first number: ")
	fmt.Scanln(&a)
	fmt.Print("Enter operator (+ - * /): ")
	fmt.Scanln(&op)
	fmt.Print("Enter second number: ")
	fmt.Scanln(&b)

	// TODO: build CLI calculator
	fmt.Println("TODO: show result")
}
