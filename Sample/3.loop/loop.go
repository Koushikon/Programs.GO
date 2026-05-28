package main

import "fmt"

// No while / do-while loop in go

func main() {

	i := 0
	for i <= 3 {
		fmt.Println("i is now: ", i)
		i++
	}

	for j := 1; j <= 5; j++ {
		fmt.Println(j, " is.")
	}

	for j := range 4 {
		for k := range j {
			fmt.Print(k, " ")
		}
		fmt.Println()
	}

	for {
		fmt.Println("End of data.")
		break
	}

	for j := range 7 {
		if j%2 == 0 {
			continue
		}
		fmt.Println(j) // Show odd no.
	}
}
