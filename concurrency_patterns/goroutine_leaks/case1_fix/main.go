package main

import (
	"fmt"
	"time"
)

func main() {

	dowork := func(done <-chan any, strings <-chan string) <-chan any {

		terminated := make(chan any)
		go func() {
			defer close(terminated)
			defer fmt.Println("dowork done byebye")

			for {
				select {
				case <-done:
					return
				case s := <-strings:
					// some random work
					fmt.Println(s)
				}
			}
		}()

		return terminated
	}

	done := make(chan any)

	terminated := dowork(done, nil)

	go func() {
		time.Sleep(2 * time.Second)
		fmt.Println("Cancelling dowork GOR..byeee")
		close(done) // without this, the GOR above will be in an infinite wait ( until program ends through main )
	}()

	<-terminated // very important. this line actually BLOCKS.
	// ( receiving from open channel with nothing in it blocks until something arrives. )
	// so it just sits and waits here. once the 'terminated' channel terminates via close(terminated), it unblocks. and program ends
	// BUT, this time we get it to print the "dowork done byebye"

}

/*

	Output :

	PS C:\Users\abhij\projects\misc\concurrency_patterns\goroutine_leaks\case1_fix> go run main.go
	Cancelling dowork GOR..byeee
	dowork done byebye

*/
