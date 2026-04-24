package main

import (
	"fmt"
	"sync"
)

/*
	Without a sync.pool the results are non deterministic, and worst case a GB of memory would've been allocated.

*/

func main() {

	var numCalcsCreated int

	pool := &sync.Pool{
		New: func() any {
			numCalcsCreated += 1
			mem := make([]byte, 1024) //1KB
			return &mem
		},
	}

	for i := 0; i < 4; i++ {
		pool.Put(pool.New())
	} // 1KB * 4 created = 4KB

	const numWorkers = 1024 * 1024 // 2^20 workers

	var wg sync.WaitGroup
	wg.Add(numWorkers)

	// fires a million GORs
	for i := numWorkers; i > 0; i-- {

		go func() {
			defer wg.Done()

			mem := pool.Get().(*[]byte) // type assertion
			// if pool has one sitting free, it hands it over. if pool is empty then New() is called.

			// output might come as different ( 5,8, 10 etc ) because apart from the 4 seeded , few more can be created ( via New() ) if the pool briefly runs dry during execution.

			defer pool.Put(mem)

			// do some xyz useful thing with the mem. ( and the defer puts it back into pool so that the next GOR can use it )
		}()
	}

	wg.Wait()
	fmt.Printf("%d calculators were created", numCalcsCreated)
}

// note : the larger the work inside the GOR, the longer that GOR will hold on to the memory. so if other new GORs dont have anything
// to get from ( ie . if the pool is dry ), then New() will be invoked more times. so more instances in that case.
