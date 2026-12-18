package entity

import (
	"database/sql"
	"time"
)

type Product struct {
	Id, Stock   int32
	Name        string
	Price       int64
	Description sql.NullString
	CreatedAt   time.Time
}
