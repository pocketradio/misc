package main

import (
	"fmt"
	"sync"
)

func main() {

	begin := make(chan any)
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done() // without defer, counter will decrement before the GOR actually finishes work.
			// so wg.wait() could return before all gors finish work. main will exit and prog ends.

			<-begin
			fmt.Printf("%v has begun", i)

		}(i)
	}

	fmt.Println("unblocking GORs...")
	close(begin)
	wg.Wait()

	/*
		so right now all GORs , once they reach the <- begin line,
		they wait for something to come through (since <- begin is a receive only channel)
		it's an open channel so all 5 GORs are going to wait forever.
		and the print line inside the GOR func, will never run.
		when close is called, the channel is closed. and the blocking is completed for all GORs
		and they all print the line based on scheduler assigned order.
	*/

	/*

		NOTE : there is a possibility of close(begin) running before the GORs complete.
		if this happens, then for the respective GORs it will return instantly with zero value. ( since chan is now closed.)
		so this kind of task is useful only for SIGNALLING type operations.

		If data transfer were to take place , this can cause leaks because of the above scenario.

	*/
}
