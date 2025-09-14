package main

import (
	"fmt"
	"log"
	"math"
	"time"
)

type Order struct {
    ID int
    Quantity int
}

func supplier(ordersChan chan<- Order) {
    for i := 1; i <=5; i++  {
        order := Order{ID: i, Quantity: int(math.Pow(2, float64(i)))}
        ordersChan <- order 
        time.Sleep(300 * time.Millisecond)
    }
    close(ordersChan)
}

func warehouse(ordersChan <-chan Order, resultsChan chan<- string) {
    remain := 50
    for order := range ordersChan {
        time.Sleep(500 * time.Millisecond)
        remain -= order.Quantity
        if remain >= 0 {
            resultsChan <- fmt.Sprintf("order %d processed, left %d items", order.ID, remain)
        } else {
            resultsChan <- fmt.Sprintf("order %d rejected: not enough items", order.ID)
        }
    }
    close(resultsChan)
}

func main() {
    ordersChan := make(chan Order) 
    resultsChan := make(chan string)
    go supplier(ordersChan) 
    go warehouse(ordersChan, resultsChan) 
    for msg := range resultsChan {
        log.Printf("операция со складом: %s", msg)
    }
}