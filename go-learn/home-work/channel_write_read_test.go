package experiments

import (
	"sync"
	"testing"
)

func writeChannel(ch chan<- int) {
	for i := 0; i <= 100; i++ {
		ch <- i
	}
	close(ch)
}

func readChannel(ch <-chan int) {

	for c := range ch {
		println(c)
	}

}

func TestChannelWriteRead(t *testing.T) {
	ch := make(chan int)

	var wg sync.WaitGroup

	wg.Add(1)

	go writeChannel(ch)

	go func() {
		defer wg.Done()
		readChannel(ch)
	}()

	wg.Wait()

}
