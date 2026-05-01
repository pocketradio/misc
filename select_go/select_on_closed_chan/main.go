package main

import (
	"fmt"
	"time"
)

func main() {

	start := time.Now()

	c := make(chan any)
	go func() {
		time.Sleep(3 * time.Second)
		close(c)
	}()

	fmt.Println("blocking on read...")

	select {
	case v, ok := <-c: // receiving from a closed channel is going to return immediately.

		// A receive unblocks in 2 ways:
		// a) A value was sent        → v = sent value,  ok = true
		// b) Channel was closed      → v = zero value,  ok = false

		fmt.Printf("value : %v\n", v)
		fmt.Printf("ok ? : %v\n", ok)
		fmt.Printf("Unblocked %v later ", time.Since(start))
	}
}

/*
	output :

	PS C:\Users\abhij\projects\misc\select_go\select_on_closed_chan> go run main.go
	blocking on read...
	value : <nil>
	ok ? : false
	Unblocked 3.0014368s later

*/
