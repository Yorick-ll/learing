package experiments

import (
	"fmt"
	"sync"
	"testing"
)

func WriteG(ch chan<- int) {
	for i := 0; i <= 100; i++ {
		ch <- i
	}

	close(ch)
}

func ReadG(ch <-chan int) {
	for c := range ch {
		fmt.Printf("%d ", c)
	}
	fmt.Println()

}

func Test2Channel(t *testing.T) {

	ch := make(chan int)
	var wg1 sync.WaitGroup
	wg1.Add(1)

	go WriteG(ch)

	go func() {
		defer wg1.Done()
		ReadG(ch)

	}()
	wg1.Wait()

}
