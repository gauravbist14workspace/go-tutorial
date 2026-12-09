package main

import (
	"fmt"
)

func fibonacci(n int, ch chan int) {
	x, y := 0, 1
	for i := 0; i < n; i++ {
		ch <- x
		x, y = y, x+y
	}
	close(ch) // Only the sender should close a channel, never the receiver OR else it cause panic.
}

func fibonacciExample1() {
	ch := make(chan int, 10)
	go fibonacci(cap(ch), ch)
	for i := range ch { // The loop receives values from the channel repeatedly until it's closed.
		fmt.Println(i)
	}
}
