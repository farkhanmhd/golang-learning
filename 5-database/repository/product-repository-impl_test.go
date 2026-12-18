package repository

import (
	"context"
	"database/sql"
	"fmt"
	golang_database "golang-database"
	"golang-database/entity"
	"testing"
)

func TestProductInsert(t *testing.T) {
	productRepository := NewProductRepository(golang_database.DB)

	product := entity.Product{
		Name:  "Product C",
		Price: 300,
		Stock: 300,
		Description: sql.NullString{
			String: "Product B Description",
			Valid:  true,
		},
	}

	result, err := productRepository.Insert(context.Background(), product)

	if err != nil {
		panic(err)
	}

	fmt.Println(result)
}

func TestProductFindById(t *testing.T) {
	productRepository := NewProductRepository(golang_database.DB)

	result, err := productRepository.FindById(context.Background(), 4)

	if err != nil {
		panic(err)
	}

	fmt.Println(result)
}

func TestProductFindAll(t *testing.T) {
	productRepositoryImpl := NewProductRepository(golang_database.DB)

	result, err := productRepositoryImpl.FindAll(context.Background())

	if err != nil {
		panic(err)
	}

	for _, product := range result {
		fmt.Println(product)
	}
}
