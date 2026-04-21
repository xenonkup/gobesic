package main

import (
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("note.txt")
	if err != nil {
		fmt.Println("TODO: handle read error")
		return
	}

	fmt.Println(string(data))
}
