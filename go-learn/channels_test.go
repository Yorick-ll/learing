package experiments

import (
	"fmt"
	"testing"
)

// 使用管道赋值和读取
func TestChannel1(t *testing.T) {
	messages := make(chan string)

	go func() {
		messages <- "ping1"
	}()

	msg := <-messages
	fmt.Println(msg)
}
