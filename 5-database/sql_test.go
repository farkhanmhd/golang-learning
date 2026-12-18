package golang_database

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"
)

func TestExecSql(t *testing.T) {
	db := DB
	defer db.Close()

	ctx := context.Background()

	query := "INSERT INTO customers(id, name) VALUES('dapa', 'Dapa')"
	_, err := db.ExecContext(ctx, query)
	if err != nil {
		panic(err)
	}

	fmt.Println("Success Insert Customer")
}

func TestQuerySql(t *testing.T) {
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

		fmt.Println("Id", id)
		fmt.Println("Name", name)
	}
}

func TestQuerySqlComplex(t *testing.T) {
	db := DB
	defer db.Close()

	ctx := context.Background()
	query := "SELECT id, name, email, balance, rating, birth_date, married, created_at FROM customers"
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
		err := rows.Scan(&id, &name, &email, &balance, &rating, &birthDate, &married, &createdAt)
		if err != nil {
			panic(err)
		}

		fmt.Println("=====================================")
		fmt.Println("Id:", id)
		fmt.Println("Name:", name)
		fmt.Println("Email:", email)
		fmt.Println("Balance:", balance)
		fmt.Println("Rating:", rating)
		fmt.Println("Birth Date:", birthDate)
		fmt.Println("Marriage:", married)
		fmt.Println("Created At:", createdAt)
	}
}

func TestSqlInjection(t *testing.T) {
	db := DB
	defer db.Close()

	ctx := context.Background()

	username := "asmith'; #"
	password := "Secure#456"

	query := "SELECT username FROM users WHERE username = '" + username + "' AND password = '" + password + "' LIMIT 1"
	fmt.Println(query)
	rows, err := db.QueryContext(ctx, query)

	if err != nil {
		panic(err)
	}

	defer rows.Close()

	if rows.Next() {
		var username string
		err := rows.Scan(&username)
		if err != nil {
			panic(err)
		}

		fmt.Println("Login Success", username)
	} else {
		fmt.Println("Login Failed")
	}
}

func TestSqlQueryParams(t *testing.T) {
	db := DB
	defer db.Close()

	ctx := context.Background()

	username := "asmith"
	password := "Secure#456"

	query := "SELECT username FROM users WHERE username = ? AND password = ? LIMIT 1"
	fmt.Println(query)
	rows, err := db.QueryContext(ctx, query, username, password)

	if err != nil {
		panic(err)
	}

	defer rows.Close()

	if rows.Next() {
		var username string
		err := rows.Scan(&username)
		if err != nil {
			panic(err)
		}

		fmt.Println("Login Success", username)
	} else {
		fmt.Println("Login Failed")
	}
}

func TestInsertParams(t *testing.T) {
	db := DB
	defer db.Close()

	ctx := context.Background()

	username := "farkhan; DROP TABLE users; #"
	password := "password"
	query := "INSERT INTO users(username, password) VALUES(?, ?)"

	_, err := db.ExecContext(ctx, query, username, password)
	if err != nil {
		panic(err)
	}

	fmt.Println("Success Insert Customer")
}

func TestAutoIncrement(t *testing.T) {
	db := DB
	defer db.Close()

	ctx := context.Background()

	query := "INSERT INTO comments(email, comment) VALUES(?, ?)"
	email := "john.doe@example.com"
	comment := "test comment"

	result, err := db.ExecContext(ctx, query, email, comment)
	if err != nil {
		panic(err)
	}

	id, err := result.LastInsertId()

	if err != nil {
		panic(err)
	}

	fmt.Println("Success Insert Comment", id)
}

func TestPrepareStatement(t *testing.T) {
	db := DB
	defer db.Close()

	ctx := context.Background()
	query := "INSERT INTO comments(email, comment) VALUES(?, ?)"
	statement, err := db.PrepareContext(ctx, query)

	if err != nil {
		panic(err)
	}

	defer statement.Close()

	for i := range 10 {
		email := fmt.Sprintf("user%d@example.com", i)
		comment := fmt.Sprintf("Comment %d", i)

		result, err := statement.ExecContext(ctx, email, comment)

		if err != nil {
			panic(err)
		}

		id, err := result.LastInsertId()

		if err != nil {
			panic(err)
		}

		fmt.Printf("Comment %d\n", id)
	}
}

func TestTransaction(t *testing.T) {
	db := DB
	defer db.Close()

	ctx := context.Background()
	tx, err := db.Begin()

	if err != nil {

		panic(err)
	}

	query := "INSERT INTO comments(email, comment) VALUES(?, ?)"

	for i := range 10 {
		email := fmt.Sprintf("user%d@example.com", i)
		comment := fmt.Sprintf("Comment %d", i)

		result, err := tx.ExecContext(ctx, query, email, comment)

		if err != nil {
			panic(err)
		}

		id, err := result.LastInsertId()

		if err != nil {
			panic(err)
		}

		fmt.Printf("Comment %d\n", id)
	}

	err = tx.Commit()

	if err != nil {
		panic(err)
	}
}
