package main

import "fmt"

func main() {

	dowork := func(strings <-chan string) <-chan any {
		completed := make(chan any)

		go func() {
			defer fmt.Println("dowork exited byebye")
			defer close(completed)

			for s := range strings {
				fmt.Println(s)
			}
		}()

		return completed
	}

	dowork(nil)
	fmt.Println("done")

}

/*
	dowork(nil) spawns a goroutine that immediately blocks forever on
	`for s := range strings` ; ranging over a nil channel never yields
	a value and never returns.

	main doesn't wait for it so it races ahead, prints "done", and exits.
	The goroutine never runs, so the deferred cleanup never fires either —
	ie. "dowork exited byebye" is never printed.

	In a toy program like this it doesn't matter — the process dies almost
	instantly anyway. BUT in a real long-lived service this goroutine
	would sit stuck in memory for the entire lifetime of the process.

	Spinning up enough of them will result in slow, silent memory creep with no
	way to cancel or join any of them


	THe fix for this is in case1_fix directory.
*/
