package main

import "fmt"

func main() {

	// Single dimentional array
	// By default array is zero valued
	var arr1 [5]int
	fmt.Println(arr1)

	arr1[4] = 150
	fmt.Println(arr1)
	fmt.Println(arr1[4])

	// Size of an array
	fmt.Println("Length of this array is ", len(arr1))

	arr2 := [4]float32{5.4, 2.7, 3.9, 6.2}
	fmt.Println("Float32 array", arr2)

	arr3 := [4]float64{54.4, 2.57, 30.69, 67.882}
	fmt.Println("Float64 array", arr3)

	// deduct the size based on no. of values
	arr4 := [...]bool{false, true, false}
	fmt.Println("Bool array", arr4)

	arr5 := [...]string{"The", "last", "of", "us."}
	fmt.Println("String array", arr5)

	// If you specify the index with : the elements in between will be zeroed.
	arr6 := [...]int{4, 3: 5, 6}
	fmt.Println("Int array", arr6)

	// You can create and initialize multi-dimensional arrays at once too.
	var arr2d [2][3]int
	for i := range 2 {
		for j := range 3 {
			arr2d[i][j] = i + j
		}
	}
	fmt.Println("2D Array of int", arr2d)

	arr2d = [2][3]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Println("2D array after assign", arr2d)

	// Go supports jagged array
	arr2dJagged := [][]int{
		{1, 2, 3},       // Row 0 with 3 elements
		{4},             // Row 1 with 1 elements
		{5, 6, 7, 8, 9}, // Row 2 with 5 elements
		{10, 11},        // Row 3 with 2 elements
	}
	fmt.Println("Jagged array of elements", arr2dJagged)

	fmt.Print("Elements:", arr2dJagged[0][2])
	fmt.Println(",", arr2dJagged[2][3])

	arr2dJagged[1] = []int{55, 56, 57}
	fmt.Println("Elements changed:", arr2dJagged[1])

	// Iterating through the jagged slice
	for i, row := range arr2dJagged {
		fmt.Printf("Row %d: %v, ", i, row)
	}

	fmt.Println("\nEnd of array.")
}
