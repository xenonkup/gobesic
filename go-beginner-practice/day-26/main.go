package main

import "fmt"

func main() {
	todos := []string{"code", "review", "sleep"}
	var index int

	fmt.Print("Enter index to delete: ")
	fmt.Scanln(&index)

	// TODO: delete todo by index safely
	fmt.Println("TODO:", todos)
}
