package main

import "fmt"

func main() {
	scores := []int{80, 90, 100}
	total := 0

	for i := 0; i < len(scores); i++ {
		total += scores[i]
	}

	average := total / len(scores)
	fmt.Println("Average:", average)

	// TODO: improve this program or create a bug and fix it yourself
}
