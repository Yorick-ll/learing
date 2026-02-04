package experiments

import (
	"fmt"
	"testing"
)

// 使用管道赋值和读取

func TestChannelBuffer(t *testing.T) {
	message := make(chan string, 2)

	message <- "hello"
	message <- "world"
	// message <- "nihao"

	fmt.Println(<-message)
	fmt.Println(<-message)
}
