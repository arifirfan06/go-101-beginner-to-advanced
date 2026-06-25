package main

import "fmt"

func main() {
	numbers := []int{1, 3, 5, 7, 10, -15}

	sum := sumup(1, 3, 5, 7)
	anotherSum := sumup(1, numbers...)
	fmt.Println(sum)
	fmt.Println(anotherSum)
}

// func sumup(startingVal int,numbers ...int) int { // this will make 1 as starting value
func sumup(initVal int, numbers ...int) int {
	sum := 0
	for _, val := range numbers {
		sum += val
	}
	return sum
}
