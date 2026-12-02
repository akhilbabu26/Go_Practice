package main

import (
	"fmt"
	"sync"
)

func main(){
	var wg sync.WaitGroup
	num := make(chan int)
	squar := make(chan int)

	

	wg.Add(1)
	go func(){
		defer wg.Done()
		for i := 0; i <= 10; i++{
			num <- i	
		}
		close(num)
	}()

	wg.Add(1)
	go func(){
		defer wg.Done()
		for x := range num{
			squar <- x*x
		}

		close(squar)
	}()

	wg.Add(1)
	go func(){
		defer wg.Done()
		for x := range squar{
			fmt.Println(x)
		}
	}()

	wg.Wait()
	fmt.Println("finished")
}