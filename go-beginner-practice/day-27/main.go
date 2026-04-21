package main

import "fmt"

func getGrade(score int) string {
	// TODO: return grade by score
	return ""
}

func main() {
	var name string
	var score int

	fmt.Print("Enter name: ")
	fmt.Scanln(&name)
	fmt.Print("Enter score: ")
	fmt.Scanln(&score)

	fmt.Println("TODO:", name, getGrade(score))
}
