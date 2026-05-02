package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {

	newRandStream := func(done <-chan any) <-chan int {

		randStream := make(chan int)
		go func() {
			defer close(randStream)
			defer fmt.Println("closure exited.")

			for {

				select {
				case <-done:
					fmt.Println("done closed. returning...")
					return

				case randStream <- rand.Int():
				}
			}
		}()
		return randStream
	}

	done := make(chan any)
	randStream := newRandStream(done)
	fmt.Println("3 random integers :")
	for i := 0; i < 3; i++ {
		fmt.Printf("%d : %d\n", i, <-randStream)
	}

	close(done)

	time.Sleep(2 * time.Second) //simulating work
	fmt.Println("\nDONE.")
}

/*

	So initially done channel is BLOCKED because nothing is read from it or written to it.
	so, when the 3 iter forloop in Main runs, it tries to read from the randStream.
	concurrently, the GOR is running, and it has an infinite loop with a for-select.
	so the select checks for 2 cases here.
	now done is blocked. so case 1 never succeeds at all before the close(done).

	after the loop ends, close(done) is going to UNBLOCK the done channel.
	and, nobody is now reading from the randStream channel ( since the main fn for loop is over )

	so randStream doesnt have a reader on the other end.
	-> so randstream <- rand.Int() will BLOCK. case 2 wont run at all hence.

	and case 1 wins immediately. so it prints "done closed. returning..."

	Now, the 2 second sleep gives more than sufficient time for the goroutine to fully complete. without it,
	main would've finished and exited the program earlier kill the GOR. Now, it can print "closure exited." and ends
	before main ends.

	in practice, a sync.wg is better here since it completely waits until the gor completes.

*/
