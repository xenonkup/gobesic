package main

import "fmt"

func main() {
	var name string
	var age int

	fmt.Print("กรุณากรอกชื่อ: ")
	fmt.Scanln(&name)

	fmt.Print("กรุณากรอกอายุ: ")
	fmt.Scanln(&age)

	fmt.Printf("สวัสดี %s, ปีนี้คุณอายุ %d ปี\n", name, age)

	if age < 18 {
		fmt.Println("ยังเป็นเยาวชน")
	} else {
		fmt.Println("บรรลุนิติภาวะแล้ว")
	}
}
