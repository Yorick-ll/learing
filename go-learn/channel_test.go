package experiments

import (
	"fmt"
	"sync"
	"testing"
)

func TestChannel(t *testing.T) {
	// 1. 无缓冲chan

	// ch := make(chan int)

	// go func() {
	// 	val := <-ch
	// 	fmt.Print(`f:`, val)
	// }()

	// ch <- 20

	// 2. 有缓冲区

	ch1 := make(chan int, 10)
	fmt.Print(`start:`, ch1)
	ch1 <- 10
	fmt.Print(`end:`, ch1)

	// fmt.Print(`start:`, ch1)
}

func TestChannelFor(t *testing.T) {
	for i := range 101 {
		fmt.Print(i)
	}
}

func WriteGoroutine(ch chan<- int) {
	for i := 0; i < 100; i++ {
		ch <- i
	}
	close(ch)

}

func ReadGoroutine(ch <-chan int) {
	for v := range ch {
		fmt.Printf("%d ", v)
	}
	fmt.Println()
}

func TestGoroutine(t *testing.T) {

	ch := make(chan int)
	var wg sync.WaitGroup
	wg.Add(1)

	go WriteGoroutine(ch)

	go func() {
		defer wg.Done()
		ReadGoroutine(ch)
	}()

	wg.Wait()
}
