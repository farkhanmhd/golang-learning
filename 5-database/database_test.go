package golang_database

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestOpenConnection(t *testing.T) {
	db, err := sql.Open("mysql", "developer:developer@(localhost:3306)/golang_database")

	if err != nil {
		panic(err)
	}

	defer db.Close()
}
