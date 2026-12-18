//go:build ignore

package main

import (
	"errors"
	"fmt"
)

type Address struct {
	City, Province, Country string
}

type Wallet struct {
	balance int
}

func (w Wallet) AddValue(amount int) {
	w.balance += amount
}

func (w *Wallet) AddPointer(amount int) {
	w.balance += amount
}

func (w *Wallet) String() string {
	return fmt.Sprintf("{%d}", w.balance)
}

func NewWallet(initial int) *Wallet {
	w := Wallet{balance: initial}
	return &w
}

type Account struct {
	Owner   string
	Balance float64
}

func NewAccount(owner string, balance float64) *Account {
	newAccount := Account{owner, balance}
	return &newAccount
}

func (a *Account) String() string {
	return fmt.Sprintf("{%f}", a.Balance)
}

func (a *Account) Deposit(amount float64) {
	if a == nil {
		fmt.Println("Account is not created yet")
		return
	}

	if amount <= 0 {
		fmt.Println("Cannot deposit less than or equal zero amount")
	} else {
		a.Balance += amount
	}
}

func (a *Account) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("Cannot withdraw less than or equal zero amount")
	} else if amount > a.Balance {
		return errors.New("Cannot withdraw more than current balance")
	} else {
		a.Balance -= amount
	}

	return nil
}

func Transfer(from, to *Account, amount float64) error {
	if amount <= 0 {
		return errors.New("Cannot transfer less than or equal zero amount")
	} else if amount > from.Balance {
		return errors.New("Cannot transfer more than current balance")
	} else {
		from.Balance -= amount
		to.Balance += amount
		return nil
	}
}

func main() {
	// Problem 1
	x := 10
	p := &x // Get the memory address of x
	fmt.Println(x, p)

	*p = 99 // Access the address and modify the data
	fmt.Println(x)

	// Problem 2
	var address1 Address = Address{"Siantar", "North Sumatera", "Indonesia"}
	address2 := &address1

	(*address2).City = "Surabaya"
	fmt.Println(address1.City) // City is now Surabaya on address1. confirmed. I dont know why it need manual parentheses and star syntax because I clearly expect u to explain it (check my prompt)

	// Problem 3
	wallet := Wallet{100}
	wallet.AddValue(50)
	wallet.AddValue(50)
	wallet.AddValue(50)
	fmt.Println(wallet.balance) // Remains 100 because its creating copy of wallet instead of giving the actual wallet through pointer

	wallet.AddPointer(50)
	wallet.AddPointer(50)
	wallet.AddPointer(50)
	fmt.Println(wallet.balance) // 250. Wallet is now accessed directly through pointer which updates the original struct value

	// Problem 4
	var addr *Address
	fmt.Println(addr)

	// panic: runtime error: invalid memory address or nil pointer dereference [signal SIGSEGV: segmentation violation code=0x2 addr=0x0 pc=0x100cbb7e4]
	// fmt.Println(addr.City)

	// Checking if addr is not nil is a way to avoid panic in runtime that might stop the app
	if addr != nil {
		fmt.Println(addr.City)
	} else {
		fmt.Println("no address set")
	}

	// Problem 5
	val := 5
	ref := &val  // ref is address of val. *ref is pointing to value of val which is 5
	ref2 := &ref // ref2 is address of ref. *ref2 pointing to value of ref which is address of val

	// 5, address of val, 5, address of ref, address of val, 5
	fmt.Println(val, ref, *ref, ref2, *ref2, **ref2)

	// Problem 6
	wallets := []Wallet{{100}, {200}, {300}}
	pointerWallets := []*Wallet{{100}, {200}, {300}}

	// Here, w is copy of each wallet inside walltes. not the actual reference
	for _, w := range wallets {
		w.balance += 10
	}

	fmt.Println(wallets)
	for _, w := range pointerWallets {
		w.balance += 10
	}
	fmt.Println(pointerWallets)

	// Problem 7
	newWallet := NewWallet(500)
	fmt.Println(newWallet)
	newWallet.AddPointer(100)
	fmt.Println(newWallet)

	// Problem 8
	accounts := []*Account{{"John", 0}, {"Jake", 0}, {"Bella", 0}}

	for _, account := range accounts {
		account.Deposit(10)
	}

	fmt.Println(accounts)

	tf1err := Transfer(accounts[0], accounts[1], 5)

	if tf1err != nil {
		fmt.Println(tf1err.Error())
	} else {
		fmt.Println(accounts[1].Balance)
	}

	tf2err := Transfer(accounts[1], accounts[2], 20)
	if tf2err != nil {
		fmt.Println(tf2err.Error())
	} else {
		fmt.Println(accounts[2].Balance)
	}

	var ghost *Account
	ghost.Deposit(10)
}
