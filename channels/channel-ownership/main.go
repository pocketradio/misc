package main

import "fmt"

func main() {

	chanOwner := func() <-chan int {
		resultStream := make(chan int, 5)
		go func() {
			defer close(resultStream)
			for i := 0; i <= 5; i++ {
				resultStream <- i
			}
		}()
		return resultStream // even though bidir , it implicitly converts to receive-only because of the return value of the chanOwn fn
	}

	stream := chanOwner()
	for result := range stream {
		fmt.Printf("Receiving: %d\n", result)
	}

	fmt.Println("done receiving :)) ")
}
