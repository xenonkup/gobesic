package main

import "fmt"

func getGrade(score int) string {
	// TODO: move grade logic here
	return ""
}

func main() {
	var score int

	fmt.Print("Enter score: ")
	fmt.Scanln(&score)

	fmt.Println("grade:", getGrade(score))
}
