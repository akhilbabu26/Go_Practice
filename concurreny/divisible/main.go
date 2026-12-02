package main

import (
	"fmt"
	"sync"
)

func main(){

	var wg sync.WaitGroup

	div3 := make(chan int)
	div5 := make(chan int)
	divBoth := make(chan int)

	wg.Add(1)
	go func(){
		defer wg.Done()
		for num := range div3{
			fmt.Println("divisible by 3:", num)
		}
	}()

	wg.Add(1)
	go func(){
		defer wg.Done()
		for num := range div5{
			fmt.Println("divisible by 5:", num)
		}
	}()

	wg.Add(1)
	go func(){
		defer wg.Done()
		for num := range divBoth{
			fmt.Println("divisible by both:", num)
		}
	}()

	for i := 1; i <= 30; i++{
		switch{
			case i%3 == 0 && i%5 == 0: divBoth <- 1
			case i%3 == 0: div3 <- i
			case i%5 == 0: div5 <- i
		}
	}

	close(div3)
	close(div5)
	close(divBoth)

	wg.Wait()

	fmt.Println("finished")
}