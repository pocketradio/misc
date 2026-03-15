package main

import "fmt"

// type transformFn func(int) int
// optional custom type in case fn types are really long and for reusage.

func main() {

	numbers := []int{1, 2, 3, 4}
	doubled := transformNumbers(&numbers, double)

	fmt.Println(doubled)
}

func transformNumbers(numbers *[]int, transform func(int) int) []int {
	dNumbers := []int{}

	for _, val := range *numbers {
		dNumbers = append(dNumbers, transform(val))
	}

	return dNumbers
}

func double(a int) int {
	return a * 2
}

// function is being passed as a parameter value to avoid unnecessary duplications. now u can add a triple() as well , just like double(),
// without having to create an entire function for it.
