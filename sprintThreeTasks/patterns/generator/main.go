package main

import (
	"fmt"
)

// Функция генератора
func GenerateWithChannel(start, end int) <-chan int {
	outputCh := make(chan int)

	go func() {
		defer func() {
			close(outputCh)
			fmt.Println("Done generating")
		}()
		for i := start; i <= end; i++ {
			outputCh <- i
		}
	}()

	return outputCh
}

func main() {
	for i := range GenerateWithChannel(57, 81) {
		fmt.Println(i)
	}
}
