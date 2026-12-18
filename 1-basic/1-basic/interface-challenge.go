//go:build ignore

package main

import (
	"errors"
	"fmt"
	"math"
)

type HasName interface {
	GetName() string
}

func SayHello(value HasName) {
	fmt.Println("Hello", value.GetName())
}

type Robot struct {
	Model string
}

func (r Robot) GetName() string {
	return "Robot-" + r.Model
}

type Person struct {
	Name string
}

type Animal struct {
	Name string
}

func (person Person) GetName() string {
	return person.Name
}

func (animal Animal) GetName() string {
	return animal.Name
}

func GreetAll(items []HasName) {
	for _, item := range items {
		SayHello(item)
	}
}

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

type Circle struct {
	Radius float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func Describe(s Shape) {
	fmt.Println("Area:", s.Area())
	fmt.Println("Perimeter:", s.Perimeter())
}

type BrokenTriangle struct {
	Base, Height float64
}

func (t BrokenTriangle) Area() float64 {
	return 0.5 * t.Base * t.Height
}

func DescribeTask3(value any) {
	fmt.Println("Got", value) // value + 1 invalid operation: value + 1 (mismatched types any and untyped int).
}

func Classify(value any) string {
	switch v := value.(type) {
	case int:
		return "integer"
	case string:
		return "text"
	case bool:
		return "flag"
	case Person:
		return "person named " + v.Name
	default:
		return "unknown type"
	}
}

func TryDouble(value any) int {
	switch v := value.(type) {
	case int:
		return v * 2
	case float64:
		return int(v * 2)
	default:
		return -1
	}
}

func TryDoubleUnsafe(value any) int {
	result := value.(int)

	return result * 2
}

type Notifier interface {
	Notify(message string) error
}

type RealEmailNotifier struct {
}

func (e RealEmailNotifier) Notify(message string) error {
	fmt.Printf("Emailing %s\n", message)

	return nil
}

type FakeNotifier struct {
	Messages []string
}

func (n *FakeNotifier) Notify(message string) error {
	n.Messages = append(n.Messages, message)
	return nil
}

func AlertUser(n Notifier, msg string) error {
	return n.Notify(msg)
}

type MyError struct{}

func (e *MyError) Error() string { return "something broke" }

func mightFail(fail bool) error {
	if fail {
		return &MyError{}
	}

	return nil
}

type CustomError struct {
	Code    int
	Message string
}

// Method dereferences fields on receiver `e`
func (e *CustomError) Error() string {
	return fmt.Sprintf("[%d] %s", e.Code, e.Message) // PANIC if e is nil
}

func doWork(fail bool) error {
	if fail {
		return &CustomError{Code: 500, Message: "Internal failure"}
	}
	// BUG: Boxes (*CustomError, nil) into the `error` interface
	return nil
}

type PaymentMethod interface {
	Pay(amount float64) error
	Name() string
	Balance() float64
}

type CreditCard struct {
	owner      string
	cardNumber string
	balance    float64
}

type PayPal struct {
	name    string
	email   string
	balance float64
}

type Crypto struct {
	key     string
	balance float64
}

func (cc CreditCard) Balance() float64 {
	return cc.balance
}

func (p PayPal) Balance() float64 {
	return p.balance
}

func (c Crypto) Balance() float64 {
	return c.balance
}

func checkValidAmount(balance, amount float64) bool {
	if amount <= 0 || amount > balance {
		return false
	}

	return true
}

func (cc *CreditCard) Pay(amount float64) error {
	isValidAmount := checkValidAmount(cc.balance, amount)

	if !isValidAmount {
		return errors.New("Invalid amount")
	}

	cc.balance -= amount
	return nil
}

func (p *PayPal) Pay(amount float64) error {
	isValidAmount := checkValidAmount(p.balance, amount)

	if !isValidAmount {
		return errors.New("Invalid amount")
	}

	p.balance -= amount
	return nil
}

func (cr *Crypto) Pay(amount float64) error {
	isValidAmount := checkValidAmount(cr.balance, amount)

	if !isValidAmount {
		return errors.New("Invalid amount")
	}

	cr.balance -= amount
	return nil
}

func (cc CreditCard) Name() string {
	return "Credit Card"
}

func (p PayPal) Name() string {
	return "PayPal"
}

func (cr Crypto) Name() string {
	return "Crypto"
}

func Checkout(method PaymentMethod, amount float64) {
	err := method.Pay(amount)

	if err != nil {
		fmt.Println(err.Error())
		return
	}

	fmt.Println("Paid via", method.Name())
	fmt.Println("Current balance:", method.Balance())
}

func DescribePayment(p any) {
	switch p.(type) {
	case *CreditCard:
		fmt.Println("Paying by plastic!")
	case *PayPal:
		fmt.Println("Paying by internet!")
	case *Crypto:
		fmt.Println("Paying anonimously!")
	default:
		fmt.Println("Invalid payment type")
	}
}

func main() {
	// Problem 1
	var hasNames []HasName = []HasName{
		Robot{"X-1"},
		Person{Name: "Farkhan"},
		Animal{Name: "Kucing"},
	}

	GreetAll(hasNames)

	// Problem 2
	circle := Circle{
		Radius: 7,
	}

	rectangle := Rectangle{
		Width:  10,
		Height: 5,
	}

	triangle := BrokenTriangle{
		Base:   7,
		Height: 14,
	}

	Describe(circle)
	Describe(rectangle)
	// Describe(triangle)
	// # command-line-arguments
	// ./interface-challenge.go:117:11: cannot use triangle (variable of struct type BrokenTriangle) as Shape value in argument to Describe: BrokenTriangle does not implement Shape (missing method Perimeter)

	fmt.Println(triangle.Area())

	// Problem 3
	DescribeTask3(1)
	DescribeTask3("some string")
	DescribeTask3(Person{"Rick"})
	DescribeTask3([]int{1, 2, 3})

	// Problem 4
	fmt.Println(TryDouble(5.50))
	// fmt.Println(TryDoubleUnsafe("Never"))

	// Problem 5
	fmt.Println(Classify(Person{"Rick"}))
	fmt.Println(Classify(1))
	fmt.Println(Classify("Some string"))
	fmt.Println(Classify(float64(5)))

	// Problem 6
	real := RealEmailNotifier{}
	fake := FakeNotifier{}

	AlertUser(real, "real")
	AlertUser(&fake, "fake")

	fmt.Printf("Recorded messages: %v\n", fake.Messages)

	// Problem 7
	err := mightFail(false)

	fmt.Println(err == nil)
	fmt.Println(doWork(false) == nil)

	// err2 := doWork(false)

	// if err2 != nil {
	// 	fmt.Println("An error occured!")
	// 	fmt.Println(err2.Error())
	// }

	// Problem 8
	cc := CreditCard{
		owner:      "Rick",
		cardNumber: "1234 1234 1234 1234",
		balance:    200,
	}

	paypal := PayPal{
		name:    "Astley",
		email:   "rickastley@email.com",
		balance: 200,
	}

	crypto := Crypto{
		key:     "as0d98as0d98asd09as8",
		balance: 200,
	}

	var payments []PaymentMethod = []PaymentMethod{&cc, &paypal, &crypto}

	for _, payment := range payments {
		Checkout(payment, 10)
		DescribePayment(payment)
	}

	errPayment := crypto.Pay(-10)

	if errPayment != nil {
		fmt.Println(errPayment)
	} else {
		fmt.Println(crypto.Balance())
	}
}
