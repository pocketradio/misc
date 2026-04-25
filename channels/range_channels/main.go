package main

import "fmt"

func main() {

	intStream := make(chan int)

	go func() {

		defer close(intStream) // without this, range will forever be waiting on intStream to send something. deadlocks.

		for i := 0; i <= 10; i++ {
			intStream <- i
		}

	}()

	for integer := range intStream { // range on a channel is always a read/receive op. u can never use range to send into a channel.
		fmt.Printf("%d", integer)
	}

}
