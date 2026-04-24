package main

import (
	"fmt"
	"sync"
)

func main() {

	/*
		Pool is just a concurrency safe set containing temporary objects that are otherwise expensive to allocate
		such as database connections, byte buffers etc.

		instead of allocating an object everytime , u can Get() one from the pool. and then you can Put() it back in there
		for other objects to reuse.

	*/

	myPool := &sync.Pool{ // pointer to the pool because u want to treat it as a shared object.
		New: func() interface{} {
			fmt.Println("creating new pool instance. ")
			return struct{}{}
		},
	}
	// if pool is empty it will call New() to create an instance. so in the below line, New() is called.

	myPool.Get()
	// creates a new instance and returns it. but it's basically wasted because it's returned and NOT stored anywhere to reuse.
	// so we lose the reference to it (it may be garbage collected later).

	instance := myPool.Get()
	// after the above line, pool was empty. so this line again invokes New().
	// now it's stored in 'instance', so we can reuse or put it back later.

	myPool.Put(instance)
	// Put() returns the instance back into the pool for reuse (not guaranteed to get the same object later)

	myPool.Get()
	// since pool has an object, New() will likely not be called
	// most probably we get the same object back here

	// but it's not guaranteed because :

	// 1) the pool may store objects in different internal slots (so Get may not see that particular object)
	// 2) the garbage collector can clear the pool at any time
}
