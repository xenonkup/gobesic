package main

import "fmt"

func calculate(a, b int) (int, int) {
	// TODO: return sum and product
	return 0, 0
}

func main() {
	var a int
	var b int

	fmt.Print("Enter a: ")
	fmt.Scanln(&a)
	fmt.Print("Enter b: ")
	fmt.Scanln(&b)

	sum, product := calculate(a, b)
	fmt.Println("sum:", sum)
	fmt.Println("product:", product)
}
