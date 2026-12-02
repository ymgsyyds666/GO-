package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Go(func() {
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("task %d done\n", i)
		})
	}

	wg.Wait()
	fmt.Println("all tasks finished")
}
