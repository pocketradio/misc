package main

import (
	"fmt"
	"time"
)

func main() {

	done := make(chan any)

	go func() {
		time.Sleep(5 * time.Second)
		close(done) // IF this line isnt there, then the 'default' wins infinitely and it never prints anything and loop runs 4ever.
	}()

	var workCtr int

loop:
	for {
		select {
		case <-done:
			break loop
		default:
			// nothing assigned so it just continues below to work simulation.
		}

		//work simulation:
		workCtr++
		time.Sleep(1 * time.Second)
	}

	fmt.Printf("%v cycles of work done before stop signal.", workCtr)
}
