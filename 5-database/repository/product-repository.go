package repository

import (
	"context"
	"golang-database/entity"
)

type ProductRepository interface {
	Insert(ctx context.Context, product entity.Product) (entity.Product, error)
	FindById(ctx context.Context, id int32) (entity.Product, error)
	FindAll(ctx context.Context) ([]entity.Product, error)
}
