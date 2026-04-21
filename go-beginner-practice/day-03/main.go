package main

import "fmt"

func multiplyTable(number int) {
	for i := 1; i <= 12; i++ {
		fmt.Printf("%d x %d = %d\n", number, i, number*i)
	}
}

func isEven(number int) bool {
	return number%2 == 0
}

func main() {
	var number int

	fmt.Print("กรุณากรอกตัวเลข: ")
	fmt.Scanln(&number)

	multiplyTable(number)

	if isEven(number) {
		fmt.Println("เลขนี้เป็นเลขคู่")
	} else {
		fmt.Println("เลขนี้เป็นเลขคี่")
	}
}
