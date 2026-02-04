package experiments

import (
	"fmt"
	"testing"
)

func ping(pings chan<- string, msg string) {
	pings <- msg
}

func pong(pings <-chan string, pongs chan<- string) {
	msg := <-pings
	pongs <- msg
}

func TestChanelDirections(t *testing.T) {
	pings := make(chan string, 1)
	pongs := make(chan string, 1)

	ping(pings, "passage message")
	// fmt.Println(<-pings)
	pong(pings, pongs)
	fmt.Println(<-pongs)
	// _pongs := <-pongs

	// fmt.Println(_pongs)
}
