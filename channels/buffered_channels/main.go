package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {

	intStream := make(chan int, 4) // buffer stream, cap 4
	var stdOutBuff bytes.Buffer    // in mem buffer. its faster than writing to stdout directly. to see races clearly

	defer stdOutBuff.WriteTo(os.Stdout) // dump everything from in mem buffer onto the stdout.

	go func() {

		defer close(intStream)
		defer fmt.Fprintln(&stdOutBuff, "Producer done")

		for i := 0; i < 5; i++ {
			fmt.Fprintln(&stdOutBuff, "Sending :", i)
			intStream <- i
		}
	}()

	for integer := range intStream { // keeps it open trying to read from the stream. loop breaks when intStream closes in the GOR
		fmt.Fprintln(&stdOutBuff, "Received integer:", integer)
	}

}

/*
	Normally, without the buffer capacity, it would print sending : 0 , add 0 to the buffer, and then block.
	then main would continue, receive it, and print received integer : 0 . and then channel unblocks again. and so on.

	but it is STILL non deterministic ; there might be a random "recevied" that might sneak in, in between all the sending's.
	it just so happens that the scheduler doesnt bother interrupting the producer GOR until it finsihes.
	the latter is on a roll, sending stuff to the stream. Producer tends to finish writes fast before main gets a turn.

*/
