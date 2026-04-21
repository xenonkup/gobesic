package main

import (
	"fmt"
	"os"
)

func main() {
	content := []byte("TODO: write your own text here\n")

	err := os.WriteFile("output.txt", content, 0644)
	if err != nil {
		fmt.Println("TODO: handle write error")
		return
	}

	fmt.Println("output.txt created")
}
