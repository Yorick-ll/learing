package experiments

import (
	"fmt"
	"testing"
	"time"
)

// 管道同步

func worker(done chan bool) {
	fmt.Println("working..")
	time.Sleep(time.Second)
	fmt.Println("done")

	done <- true
}
func TestChannelSynchronization(t *testing.T) {
	done := make(chan bool, 1)
	go worker(done)

	<-done
}
