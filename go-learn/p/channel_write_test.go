package experiments

import (
	"fmt"
	"testing"
)

func Write(ch chan<- int) {
	for i := 0; i <= 1000; i++ {
		ch <- i
	}
	close(ch)
}

func Read(ch <-chan int) {
	for i := range ch {
		fmt.Println(i)
	}
}

// func TestChannel(t *testing.T) {
// 	ch := make(chan int)
// 	var wg sync.WaitGroup

// 	wg.Add(1)

// 	go Write(ch)

// 	go func() {
// 		defer wg.Done()
// 		Read(ch)
// 	}()
// 	wg.Wait()
// }

// func TestChannel(t *testing.T) {
// 	ch := make(chan int)

// 	go Write(ch)

// 	<-ch

// 	Read(ch)
// }

func TestChannel(t *testing.T) {
	ch := make(chan int)

	go Write(ch)

	Read(ch)
}
