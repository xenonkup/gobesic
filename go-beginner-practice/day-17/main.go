package main

import "fmt"

func main() {
	var number int

	fmt.Print("Enter number: ")
	_, err := fmt.Scanln(&number)
	if err != nil {
		fmt.Println("TODO: handle input error")
		return
	}

	fmt.Println("number:", number)
}
