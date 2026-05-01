package main

import (
	"fmt"
	"sync"
)

func main() {

	c1 := make(chan any)
	close(c1)
	c2 := make(chan any)
	close(c2)
	// both closed. can only receive . but even if they do , it'll just give nil, false each time.

	var c1count, c2count int

	wg := sync.WaitGroup{}

	wg.Add(1) // spawning only one GOR

	go func() {
		defer wg.Done()
		for i := 1000; i >= 0; i-- {
			select {
			case <-c1:
				c1count += 1
			case <-c2:
				c2count += 1
			}
		}
	}()
	wg.Wait()
	fmt.Printf("c1 count : %v \n\nc2 count : %v", c1count, c2count)
}

/*
	Output :

	PS C:\Users\abhij\projects\misc\select_go\select_random_closed_chans> go run main.go
	c1 count : 510

	c2 count : 491
	PS C:\Users\abhij\projects\misc\select_go\select_random_closed_chans> go run main.go
	c1 count : 492

	c2 count : 509
	PS C:\Users\abhij\projects\misc\select_go\select_random_closed_chans> go run main.go
	c1 count : 505

	c2 count : 496

*/

/*
	Note from the book (pg 80):

	The Go runtime will perform a pseudorandom uniform selection over the set of case statements. This just means that of
	your set of case statements, each has an equal chance of being selected as all the
	others.

*/

/*
	var c <-chan tnt
	select {
		case <-c
		case <-time.After(1 * time.Second):
		fmt.Println("Timed out.")
	}

	consider the above : we have a nil channel. you can never read from a nil channel. so the case <- c blocks
	so it times out in a select statement.
*/
