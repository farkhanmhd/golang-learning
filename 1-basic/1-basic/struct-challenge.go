//go:build ignore

package main

import (
	"errors"
	"fmt"
)

type Counter struct {
	count int
}

func (c Counter) increment() Counter {
	c.count++
	return c
}

type Point struct {
	X, Y int
}

type Path struct {
	Points []int
}

type Animal struct {
	Name string
}

func (a Animal) speak() {
	fmt.Println(a.Name, "makes a sound")
}

type Cat struct {
	Animal
	Breed string
}

func (c Cat) speak() {
	fmt.Println(c.Name, "Meow")
}

type Address struct {
	City string
}

type Employee struct {
	Name    string
	Address Address
}

type BankAccount struct {
	owner   string
	balance int
}

func NewBankAccount(owner string, initialBalance int) (BankAccount, error) {
	if initialBalance < 0 {
		return BankAccount{"", 0}, errors.New("Initial balance cannot be less than 0")
	}

	return BankAccount{owner, initialBalance}, nil
}

func (b BankAccount) Withdraw(amount int) (BankAccount, error) {
	if amount > b.balance {
		return b, errors.New("Cannot withdraw more than current balance")
	}

	if amount <= 0 {
		return b, errors.New("Cannot withdraw 0 or negative amount")
	}

	b.balance -= amount
	return b, nil
}

type Inventory struct {
	FixedSlots [3]string
	Items      []string
	Count      int
}

type Book struct {
	Title     string
	Author    string
	Available bool
}

type Library struct {
	Books []Book
}

func (l Library) CheckOut(title string) (Library, error) {
	for i := range l.Books {
		if l.Books[i].Title == title {
			if !l.Books[i].Available {
				return l, errors.New("Book is already checked out")
			}

			l.Books[i].Available = false
			return l, nil
		}
	}

	return l, errors.New("Book not found")
}

func (l Library) Return(title string) (Library, error) {
	for i := range l.Books {
		if l.Books[i].Title == title {
			if l.Books[i].Available {
				return l, errors.New("Book is already in library")
			}

			l.Books[i].Available = true
			return l, nil
		}
	}

	return l, errors.New("Book not found")
}

func (l Library) ListAvailable() []string {
	var books []string

	for _, book := range l.Books {
		if book.Available {
			books = append(books, book.Title)
		}
	}

	return books
}

func main() {
	c := Counter{count: 0}

	// wont update the count
	// c.increment()

	c = c.increment()
	c = c.increment()
	c = c.increment()

	fmt.Println(c.count)

	p1 := Point{1, 2}
	p2 := Point{1, 2}
	fmt.Println(p1 == p2)

	// path1 := Path{[]int{1, 2}}
	// path2 := Path{[]int{1, 2}}

	// compile error
	// fmt.Println(path1 == path2)

	cat := Cat{Animal{"Oren"}, "Orange Cat"}
	cat.Animal.speak()

	anonymousStruct := struct {
		Name  string
		Score int
	}{"Rick", 100}

	anonymousStructs := []struct {
		Name  string
		Score int
	}{{"Astley", 100}, {"Wick", 90}, {"John", 80}}

	fmt.Println(anonymousStruct)

	for _, s := range anonymousStructs {
		fmt.Println(s)
	}

	employees := []Employee{
		{Name: "A", Address: Address{City: "Medan"}},
		{Name: "B", Address: Address{City: "Jakarta"}},
	}

	for i := range employees {
		// emp.Address.City = "Changed"
		employees[i].Address.City = "Changed"
	}

	fmt.Println(employees)

	account, err := NewBankAccount("John", -50)

	if err != nil {
		fmt.Println(err.Error())
	}

	account, err = account.Withdraw(0)

	if err != nil || account.balance > 0 {
		fmt.Println(err.Error())
	} else {
		fmt.Println(account)
	}

	inv1 := Inventory{
		FixedSlots: [3]string{"iPhone", "Macbook", "iPad"},
		Items:      []string{"Airpods", "AirTag", "Mac Mini"},
		Count:      6,
	}

	inv2 := inv1

	inv2.FixedSlots[0] = "MacPro" // Not updated on inv1.
	inv2.Items[0] = "Display XDR" // Updated on inv1. Referenced
	inv2.Count = 5                // Not updated on inv1
	fmt.Println(inv1)
	fmt.Println(inv2)

	lib := Library{
		Books: []Book{
			{Title: "The Go Programming Language", Author: "Alan Donovan", Available: true},
			{Title: "Clean Code", Author: "Robert C. Martin", Available: true},
			{Title: "Design Patterns", Author: "Erich Gamma", Available: true},
			{Title: "The Pragmatic Programmer", Author: "David Thomas", Available: true},
			{Title: "Refactoring", Author: "Martin Fowler", Available: true},
		},
	}

	before := lib
	lib, err = lib.CheckOut("The Go Programming Language")

	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println(lib)
	}

	lib, err = lib.CheckOut("Clean Code")

	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println(lib)
	}

	lib, err = lib.Return("Clean Code")

	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println(lib)
	}

	fmt.Println("Available Books:", lib.ListAvailable())
	fmt.Println("before (never reassigned):", before)
	fmt.Println("lib (after all operations):", lib)
}
