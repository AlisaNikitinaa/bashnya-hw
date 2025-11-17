package main

import (
	"fmt"
	"time"
)

func worker(num int, task chan string, finish chan bool) {
	for {
		select {
		case <-finish:
			fmt.Printf("Рабочий %d остановился\n", num)
			return
		case tasks := <-task:
			fmt.Printf("Рабочий %d будет делать %s\n", num, tasks)
		}
	}
}

func main() {
	fmt.Println("Сколько рабочих запустить?")
	var NumWorker int
	fmt.Scan(&NumWorker)

	if NumWorker <= 0 {
		NumWorker = 3
		fmt.Println("Будут работать 3 рабочих")
	}

	task := make(chan string)
	finish := make(chan bool)

	for i := 1; i <= NumWorker; i++ {
		go worker(i, task, finish)
	}

	count := 0
	go func() {
		for {
			data := fmt.Sprintf("задание №%d", count)
			task <- data
			count++
			time.Sleep(500 * time.Millisecond)
		}
	}()

	time.Sleep(5 * time.Second)

	for i := 0; i < NumWorker; i++ {
		finish <- true
	}

	time.Sleep(1 * time.Second)
	fmt.Println("Все рабочие остановились")
}
