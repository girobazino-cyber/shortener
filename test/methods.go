package main

import "fmt"

type Account struct {
	balance int
}

func (a *Account) Deposit(cash int) {
	a.balance += cash
}

func (a *Account) Withdraw(minusCash int) error {
	if minusCash > a.balance {
		return fmt.Errorf("недостаточно средств,нужно %d,есть %d", minusCash, a.balance)
	}
	a.balance -= minusCash
	return nil
}

func (a *Account) Balance() int {
	return a.balance
}

type BalanceGetter interface {
	Balance() int
}

func main() {
	a := &Account{}
	a.Deposit(100)
	fmt.Println(a.Withdraw(30))
	fmt.Println(a.Withdraw(500))
	fmt.Println(a.Balance())

	var q Account // не указатель!
	var g BalanceGetter = q
	fmt.Println(g.Balance())
}

//<nil>
//недостаточно средств: баланс 70, нужно 500
//70
