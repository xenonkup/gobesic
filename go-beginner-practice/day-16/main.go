package main

import "fmt"

type Student struct {
	Name string
	Age  int
}

func (s Student) Introduce() {
	// TODO: print introduction
}

func main() {
	student := Student{Name: "Beam", Age: 22}
	student.Introduce()
	fmt.Println("TODO: add method body")
}
