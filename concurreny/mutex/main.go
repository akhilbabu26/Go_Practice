package main

import (
	"fmt"
	"sync"
)

type Wallet struct{
	balance int
	mu sync.Mutex
}

func (w *Wallet) Withdraw(amount int) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.balance < amount{
		fmt.Printf("transaction failed! remainning balance: %d\n", w.balance)
		return false
	}

	w.balance -= amount

	fmt.Printf("transaaction successfull remainning balance: %d\n", w.balance)
	return false
}

func main(){
	wallet := Wallet{
		balance: 1000,
	}
	var wg sync.WaitGroup

	wg.Add(5)
	for i := 0; i < 5; i++{
		go func(){
			defer wg.Done()
			wallet.Withdraw(600)
		}()
	}

	// go func(){
	// 	defer wg.Done()
	// 	wallet.Withdraw(600)
	// }()
	// go func(){
	// 	defer wg.Done()
	// 	wallet.Withdraw(600)
	// }()

	wg.Wait()
	fmt.Println(wallet.balance)
}