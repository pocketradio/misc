package main

import "fmt"

func hello() {
	fmt.Println("hi")
}

func getTransformerFunction() transformFn {
	return double // MUST NOT BE EXECUTED. the fn is just being returned as a value.
}

// refer functions_as_parameters*
