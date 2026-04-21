package main

import "fmt"

func main() {
	todos := []string{}
	var task string

	fmt.Print("Enter task: ")
	fmt.Scanln(&task)

	// TODO: append task and print all todos
	fmt.Println("TODO:", todos)
}
