package main

import "fmt"

type Student struct {
	Name  string
	Age   int
	Grade string
}

func main() {
	students := []Student{
		{Name: "Ann", Age: 20, Grade: "A"},
		{Name: "Bee", Age: 21, Grade: "B"},
	}

	// TODO: loop and print each student nicely
	fmt.Println("TODO:", students)
}
