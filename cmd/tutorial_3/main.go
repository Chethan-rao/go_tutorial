package main

import "fmt"

// Pointer
// A pointer is a variable that stores the memory address of another variable.
// The * operator is used to dereference a pointer.
// The & operator is used to get the memory address of a variable.

// Pointers are used to pass arguments by reference.

func main() {
	// Pointer
	// var a int = 10
	// var b *int = &a
	// fmt.Println(a, b)
	// fmt.Println(*b)

	// Runtime Error
	// var b *int;
	// fmt.Println(*b)

	// When we send a array to a function, it is passed by value.
	// So, if we change the value of the array, it will not change the original array.
	var arr1 [5]float64 = [5]float64{1, 2, 3, 4, 5}
	var arr2 = square(arr1)
	fmt.Printf("arr1 %v\n", arr1)
	fmt.Printf("arr2 %v\n", arr2)

	// When we send a slice to a function, it is passed by reference.
	// So, if we change the value of the slice, it will change the original slice.
	var slice [5]float64 = [5]float64{1, 2, 3, 4, 5}
	var slice2 = changeArray(&slice)
	fmt.Printf("slice %v\n", slice)
	fmt.Printf("slice2 %v\n", slice2)
}

// Pass by value
func square(thing2 [5]float64) [5]float64 {
	for i := range 5 {
		thing2[i] = thing2[i] * thing2[i]
	}
	return thing2
}

// Pass by reference
func changeArray(thing3 *[5]float64) [5]float64 {
	for i := range thing3 {
		thing3[i] = thing3[i] * thing3[i]
	}

	return *thing3
}
