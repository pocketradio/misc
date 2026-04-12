package main

import (
	"fmt"
	"sync"
)

func main() {

	type Button struct {
		Clicked *sync.Cond
	}

	button := Button{Clicked: sync.NewCond(&sync.Mutex{})}

	subscribe := func(c *sync.Cond, fn func()) {

		var goroutineRunning sync.WaitGroup
		goroutineRunning.Add(1)

		go func() {
			goroutineRunning.Done()

			// calling Done decrements the counter by 1. waitgroup = 0 -> so now, subscribe returns. and MAIN can proceed.
			// goroutinerunning.Wait() is called right before that
			// this waits for counter to hit 0. once it hits 0 it immediately returns to main
			// so Done() invokes this, and subscribe returns. goes back to main. calls the next GOR
			// gor1 continues executing , locks the CS and continues.

			// meanwhile subscribe now calls the 2nd GOR , and the same process happens. same for 3rd GOR as well.

			// now by this time GOR1 ( and perhaps even gor2 ) would've finished executing and would be stuck in c.Wait() ( waiting for the broadcast ). lets assume they do.

			// NOTE : the fn() still wouldn't have run. it is AFTER c.Wait(). once the broadcast fires, the GORs reacquire the lock and execution continues to the next line ( fn() )
			// thereby ensuring that they all print almost instantly after one another. ( depending on go scheduler order of course )

			// towards their end there is a c.Wait(). this puts them into the FIFO queue.

			// when subscribe's 3rd call returns , it calls broadcast(). assuming gor3 completes, which it will in 99.9% of the cases because of the go scheduler,
			// the broadcast is then sent to everything in the FIFO queue. so all 3 goroutines get that.

			// now the broadcast doesnt do anything except for ensuring they all run at once.

			// the goroutines can individually perform different things based on what fn() is , but they all run in coordination.

			c.L.Lock()
			defer c.L.Unlock()
			c.Wait()
			fn()
		}()

		goroutineRunning.Wait()
	}

	// clickRegistered keeps main alive until all 3 handlers finish
	var clickRegistered sync.WaitGroup
	clickRegistered.Add(3)

	subscribe(button.Clicked, func() {
		fmt.Println("Maximizing window.")
		clickRegistered.Done()
	})

	subscribe(button.Clicked, func() {
		fmt.Println("Displaying annoying dialog box!")
		clickRegistered.Done()
	})

	subscribe(button.Clicked, func() {
		fmt.Println("Mouse clicked.")
		clickRegistered.Done()
	})

	// simulates button click — wakes all 3 goroutines sitting in Wait()
	button.Clicked.Broadcast()

	// wait for all 3 handlers to finish before exiting
	clickRegistered.Wait()
}
