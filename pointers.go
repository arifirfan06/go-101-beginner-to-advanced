package main

import "fmt"

func main() {
	age := 32
	agePointer := &age
	fmt.Println("age:", *agePointer)
	editAdultYear(agePointer)
	fmt.Println(age)

}

func editAdultYear(age *int) {
	// return *age - 18
	*age = *age - 18
}
