package main

/*
Docs: https://gobyexample.com/variables
*/

import (
	"fmt"
	"math"
)

const s string = "HOME"

func main() {
	var a = 1
	fmt.Println(a)

	var a1 int = 11
	fmt.Println(a1)

	var b = "Cooch Behar"
	fmt.Println(b)

	var b1 string = "COB"
	fmt.Println(b1)

	var c, d int = 6, 7
	fmt.Println(c, d)

	var e, f string = "Show", "Two"
	fmt.Println(e, f)

	g := "Human"
	fmt.Println(g)

	h := 77
	fmt.Println(h)

	fmt.Println(s)

	const n = 5000000
	const o = 3e20 / n

	fmt.Println(n)
	fmt.Println(o)

	fmt.Println(int64(o))
	fmt.Println(math.Sin(n))

	var isOdd bool = false
	fmt.Println(isOdd)
}
