package golang_database

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"
)

func TestInsertCustomer(t *testing.T) {
	db := DB
	defer db.Close()
	ctx := context.Background()

	query := "INSERT INTO customers (id, name, email) VALUES (?, ?, ?)"
	id := "cust-001"
	name := "Budi"
	email := "budi@example.com"

	_, err := db.ExecContext(ctx, query, id, name, email)

	if err != nil {
		panic(err)
	}

	fmt.Println("Inserted 1 User")
}

func TestInsertCustomerUnsafe(t *testing.T) {

	query := "INSERT INTO customers (id, name, email) VALUES ('cust-002', 'testuser' #', 'user@test.com')"

	fmt.Println(query)
}

func TestGetAllCustomers(t *testing.T) {
	db := DB
	defer db.Close()

	ctx := context.Background()

	query := "SELECT id, name FROM customers"
	rows, err := db.QueryContext(ctx, query)

	if err != nil {
		panic(err)
	}

	defer rows.Close()

	if err := rows.Err(); err != nil {
		panic(err)
	}

	for rows.Next() {
		var id, name string
		err := rows.Scan(&id, &name)

		if err != nil {
			panic(err)
		}

		fmt.Println(id, name)
	}
}

func TestGetCustomerDetail(t *testing.T) {
	db := DB
	defer db.Close()

	ctx := context.Background()

	query := "SELECT id, name, email, balance, rating, birth_date, created_at, married FROM customers"

	rows, err := db.QueryContext(ctx, query)

	if err != nil {
		panic(err)
	}

	defer rows.Close()

	if err := rows.Err(); err != nil {
		panic(err)
	}

	for rows.Next() {
		var (
			id, name  string
			email     sql.NullString
			balance   int32
			rating    float64
			birthDate sql.NullTime
			createdAt time.Time
			married   bool
		)

		err := rows.Scan(&id, &name, &email, &balance, &rating, &birthDate, &createdAt, &married)

		if err != nil {
			panic(err)
		}

		fmt.Println("===============================================")
		fmt.Println("ID:", id)
		fmt.Println("Name:", name)
		fmt.Println("Email:", email)
		fmt.Println("Balance:", balance)
		fmt.Println("Birth Date:", birthDate)
		fmt.Println("Created At:", createdAt)
		fmt.Println("Married:", married)
	}
}

func TestCreateOrder(t *testing.T) {
	db := DB
	defer db.Close()

	ctx := context.Background()

	query := "INSERT INTO orders (customer_email, product_name, quantity) VALUES (?, ?, ?)"

	email := "customer@test.com"
	product := "Test Product"
	qty := 3

	result, err := db.ExecContext(ctx, query, email, product, qty)

	if err != nil {
		panic(err)
	}

	id, err := result.LastInsertId()

	if err != nil {
		panic(err)
	}

	fmt.Println("Inserted 1 Order. ID:", id)
}

func TestBulkNotifications(t *testing.T) {
	db := DB
	defer db.Close()
	ctx := context.Background()

	query := "INSERT INTO notifications(customer_email, message) VALUES (?, ?)"

	statement, err := db.PrepareContext(ctx, query)

	if err != nil {
		panic(err)
	}

	defer statement.Close()

	for i := 1; i <= 15; i++ {
		email := fmt.Sprintf("user%d@tokoku.com", i)
		message := fmt.Sprintf("Message %d", i)

		result, err := statement.ExecContext(ctx, email, message)
		if err != nil {
			panic(err)
		}

		id, err := result.LastInsertId()

		if err != nil {
			panic(err)
		}

		fmt.Printf("Notifikasi %d Sent to %s\n", id, email)
	}
}

func TestCheckoutSuccess(t *testing.T) {
	db := DB
	defer db.Close()
	ctx := context.Background()

	tx, err := db.Begin()

	if err != nil {
		panic(err)
	}

	query := "INSERT INTO orders (customer_email, product_name, quantity) VALUES (?, ?, ?)"

	for i := range 3 {
		email := fmt.Sprintf("customer%d@test.com", i)
		product := fmt.Sprintf("Product %d", i)

		result, err := tx.ExecContext(ctx, query, email, product, i)

		if err != nil {
			panic(err)
		}

		id, err := result.LastInsertId()

		if err != nil {
			panic(err)
		}

		fmt.Printf("Inserted new Order #ID: %d\n", id)
	}

	err = tx.Commit()

	if err != nil {
		panic(err)
	}

	getQuery := "SELECT id, customer_email, product_name, quantity FROM orders"
	rows, err := db.QueryContext(ctx, getQuery)

	if err != nil {
		panic(err)
	}

	if err := rows.Err(); err != nil {
		panic(err)
	}

	for rows.Next() {
		var (
			email, product string
			id, qty        int32
		)

		err := rows.Scan(&id, &email, &product, &qty)

		if err != nil {
			panic(err)
		}

		fmt.Printf("%d, %s, %s, %d\n", id, email, product, qty)
	}
}

func TransferSaldo(db *sql.DB, ctx context.Context, fromId int32, toId int32, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("Amount must be positive")
	}
	tx, err := db.Begin()

	if err != nil {
		return err
	}

	defer tx.Rollback()

	selectQuery := "SELECT id, customer_name, balance FROM wallets WHERE id = ? LIMIT 1 FOR UPDATE"
	updateBalanceQuery := "UPDATE wallets SET balance = balance + ? WHERE id = ?"

	fromRows, err := tx.QueryContext(ctx, selectQuery, fromId)

	if err != nil {
		return err
	}

	var (
		id      int32
		name    string
		balance int64
	)

	if fromRows.Next() {
		if err := fromRows.Scan(&id, &name, &balance); err != nil {
			return err
		}
	} else {
		return fmt.Errorf("sender wallet not found")
	}

	fromRows.Close()

	if amount > balance {
		return fmt.Errorf("INSUFFICIENT BALANCE")
	}

	toRows, err := tx.QueryContext(ctx, selectQuery, toId)

	if !toRows.Next() {
		return fmt.Errorf("recipient wallet not found")
	}

	toRows.Close()
	if _, err := tx.ExecContext(ctx, updateBalanceQuery, -amount, fromId); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, updateBalanceQuery, amount, toId); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func TestTransferSuccess(t *testing.T) {
	err := TransferSaldo(DB, context.Background(), 1, 2, 30000)

	if err != nil {
		panic(err)
	}
	fmt.Println("Transfer Success")
}

func TestTransferInsufficientBalance(t *testing.T) {
	err := TransferSaldo(DB, context.Background(), 1, 2, 99999999)

	if err != nil {
		fmt.Println(err)
		fmt.Println("TEST SUCCESS")
	}

}

func TestTransferToInvalidId(t *testing.T) {
	err := TransferSaldo(DB, context.Background(), 1, 3, 10000)

	if err != nil {
		fmt.Println(err)
		fmt.Println("TEST SUCCESS")
	}
}
