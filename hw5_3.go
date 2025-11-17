package main

import (
	"fmt"
	"sync"
)

func main() {
	mapa := make(map[string]int)
	var mutex sync.Mutex
	var waitgr sync.WaitGroup
	for i := 0; i < 5; i++ {
		waitgr.Add(1)
		go func(num int) {
			defer waitgr.Done()
			mutex.Lock()
			key := fmt.Sprintf("ключ_%d", num)
			value := num * 100
			mapa[key] = value
			mutex.Unlock()

		}(i)
	}
	waitgr.Wait()
	mutex.Lock()
	for key, value := range mapa {
		fmt.Printf("%s : %d\n", key, value)
	}
	mutex.Unlock()

}
