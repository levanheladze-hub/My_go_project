package main

import (
	"fmt"
)

// 1 этап. Генератор чисел
func generator(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

// 2 этап. Умножение на 2
func multiply(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * 2
		}
		close(out)
	}()
	return out
}

// 3 этап. Печать результата
func printResult(in <-chan int) {
	for n := range in {
		fmt.Println(n)
	}
}

func main() {
	printResult(multiply(generator(10, 2, 31, 45, 6)))
}
