package main

import (
	"fmt"
	"time"
)

// If, else if, else, switch

func main() {

	var num int = 7
	if num%2 == 0 { // if and else
		fmt.Printf("Even")
	} else {
		fmt.Println("Odd")
	}

	if 8%3 == 0 {
		fmt.Println("Not divisable by 3")
	}

	var age int = 17
	if age >= 1 && age <= 18 {
		fmt.Println("You are not an adult.")
	}

	var name string = "Sagar"
	if name == "Sagar" || age >= 18 {
		fmt.Println("You're an adult.")
	}

	if number := 2; number < 2 {
		fmt.Println("Less than 2.")
	} else if number > 2 {
		fmt.Println("Greater than 2.")
	} else {
		fmt.Println("Equal to 2.")
	}

	fmt.Println("End of if world.")

	/**
	 * Switch condition
	 */
	num = 1
	switch num {
	case 1, 2:
		fmt.Println("One or Two.")
	case 3:
		fmt.Println("Three.")
	case 4:
		fmt.Println("Four is last.")
	}

	fmt.Println(time.Now().Day())
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("Its weekend.")
	default:
		fmt.Println("Its weekday.")
	}

	var t time.Time = time.Now()
	switch {
	case t.Hour() < 12:
		fmt.Println("Its before noon.")
	default:
		fmt.Println("Its after noon.")
	}

	whoamI := func(i any) {
		switch t := i.(type) {
		case bool:
			fmt.Println("Its bool.")
		case int:
			fmt.Println("Its int.")
		case string:
			fmt.Println("Its string.")
		default:
			fmt.Printf("Not found type. %T", t)
		}
	}

	whoamI(1)
	whoamI(false)
	whoamI("data")
	whoamI(7.0)
}
