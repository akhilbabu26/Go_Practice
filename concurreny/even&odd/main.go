package main

import (
	"fmt"
	"sync"
)

func main(){
	var wg sync.WaitGroup

	even := make(chan bool)
	odd := make(chan bool)

	wg.Add(1)
	go func(){
		defer wg.Done()
		for i := 0; i <= 10; i += 2{
			<- even
			fmt.Println(i)
			if i < 10{
				odd <- true
			}
		}
	}()

	wg.Add(1)
	go func(){
		defer wg.Done()
		for i := 1; i <= 10; i += 2{
			<- odd
			fmt.Println(i)
			even <- true
		}
	}()

	even <- true

	wg.Wait()
	close(even)
	close(odd)

	fmt.Println("finished")
}