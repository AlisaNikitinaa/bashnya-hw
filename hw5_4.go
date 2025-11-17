package main

import "fmt"

func main() {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	inputChan := make(chan int)
	outputChan := make(chan int)

	go func() {
		for _, num := range numbers {
			inputChan <- num
		}
		close(inputChan)
	}()

	go func() {
		for num := range inputChan {
			outputChan <- num * 2
		}
		close(outputChan)
	}()

	fmt.Println("Результаты:")
	for result := range outputChan {
		fmt.Println(result)
	}
}
