package main

import "fmt"

func main() {

	var receiveChan <-chan any
	var sendChan chan<- any

	datastream := make(chan any)

	receiveChan = datastream
	sendChan = datastream

	fmt.Printf("%v , %v", receiveChan, sendChan)
}

// output :

// PS C:\Users\abhij\projects\misc\channels\basics> go run .\main.go
// 0xc000074070 , 0xc000074070
