package main

import "fmt"

func add(a, b int) int {
	// TODO: return sum
	return 0
}

func main() {
	var a int
	var b int

	fmt.Print("Enter a: ")
	fmt.Scanln(&a)
	fmt.Print("Enter b: ")
	fmt.Scanln(&b)

	fmt.Println("TODO:", add(a, b))
}
