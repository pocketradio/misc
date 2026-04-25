package main

import "fmt"

func main() {

	writeStream := make(chan string)

	go func() {

		if 0 != 1 {
			return
		}

		// never reached :
		writeStream <- "hello there"

	}()

	fmt.Printf("%v", <-writeStream) // Main is now waiting on writestream to send something. because <- writeStream is a blocking operation.

	fmt.Println("hiii") // this will never run.
}

// Note : even if there's another GOR in the scheduler, it will not run cuz the moment Go sees the deadlock it panics and kills the program

/*

Output :

fatal error: all goroutines are asleep - deadlock!

goroutine 1 [chan receive]:
main.main()
        C:/Users/abhij/projects/misc/channels/deadlock_eg/main.go:20 +0x4b
exit status 2

*/
