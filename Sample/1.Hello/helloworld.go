package main

/*
Docs 1: https://gobyexample.com/hello-world
Docs 2: https://gobyexample.com/values
*/

import "fmt"

func main() {
	fmt.Println("Hello World")

	fmt.Print("Go")
	fmt.Print(" Lang")

	fmt.Println("\nGo" + " Lang v1.22")
	fmt.Println("Sum is: ", 2+2)
	fmt.Println("Sum is: ", 2*2.1/3)

	fmt.Println(true && false)
	fmt.Println(true || false)
	fmt.Println(!true)
}
