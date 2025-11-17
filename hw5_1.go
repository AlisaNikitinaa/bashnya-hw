package main

import (
	"fmt"
	"sync"
)

func sq(num int, waitgr *sync.WaitGroup, chanel chan int) {
	defer waitgr.Done()
	res := num * num
	chanel <- res
}

func main() {
	n := []int{2, 4, 6, 8, 10}
	var waitgr sync.WaitGroup
	chanel := make(chan int, len(n))
	for _, num := range n {
		waitgr.Add(1)
		go sq(num, &waitgr, chanel)
	}

	waitgr.Wait()
	close(chanel)

	summa := 0
	for sqq := range chanel {
		summa += sqq

	}

	fmt.Printf("Сумма квадратов : %d", summa)
}
