package main

import "fmt"

type transformFunc func(int) int

func main() {
	numbers := []int{2, 4, 6, 8}
	moreNumbers := []int{4, 3, 5, 7}
	double := transformNumbers(&numbers, double)
	triple := transformNumbers(&numbers, triple)

	fmt.Println(double, triple)
	transformerFn1 := getTransformerFunction(&numbers)
	transformerFn2 := getTransformerFunction(&moreNumbers)

	transformedNumber := transformNumbers(&numbers, transformerFn1)
	moretransformerNumbers := transformNumbers(&moreNumbers, transformerFn2)
	fmt.Println(transformedNumber)
	fmt.Println(moretransformerNumbers)
}

func transformNumbers(number *[]int, transform transformFunc) []int {
	dNumbers := []int{}
	for _, val := range *number {
		dNumbers = append(dNumbers, transform(val))
	}
	return dNumbers
}

func getTransformerFunction(numbers *[]int) transformFunc {
	if (*numbers)[0] == 2 {
		return double
	} else {
		return triple
	}

}

func double(number int) int {
	return number * 2
}

func triple(number int) int {
	return number * 3
}
