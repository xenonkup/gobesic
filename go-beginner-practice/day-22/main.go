package main

import "fmt"

type Student struct {
	Name string
}

func main() {
	students := []Student{{Name: "Ann"}, {Name: "Bee"}}
	scores := map[string]int{"Ann": 80, "Bee": 92}

	// TODO: loop students and show score from map
	fmt.Println("TODO:", students, scores)
}
