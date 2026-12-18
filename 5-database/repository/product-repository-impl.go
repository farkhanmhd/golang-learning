package repository

import (
	"context"
	"database/sql"
	"errors"
	"golang-database/entity"
	"strconv"
)

type productRepositoryImpl struct {
	DB *sql.DB
}

func (repository *productRepositoryImpl) Insert(ctx context.Context, product entity.Product) (entity.Product, error) {
	query := "INSERT INTO products(name, price, stock, description) VALUES (?, ? ,?, ?)"

	result, err := repository.DB.ExecContext(ctx, query, product.Name, product.Price, product.Stock, product.Description)

	if err != nil {
		return product, err
	}

	id, err := result.LastInsertId()

	if err != nil {
		return product, err
	}

	product.Id = int32(id)
	return product, nil
}

func (repository *productRepositoryImpl) FindById(ctx context.Context, id int32) (entity.Product, error) {
	query := "SELECT id, name, price, stock, description, created_at FROM products WHERE id = ? LIMIT 1"
	product := entity.Product{}

	rows, err := repository.DB.QueryContext(ctx, query, id)

	if err != nil {
		return product, err
	}

	if err := rows.Err(); err != nil {
		return product, err
	}

	defer rows.Close()

	if rows.Next() {
		err := rows.Scan(&product.Id, &product.Name, &product.Price, &product.Stock, &product.Description, &product.CreatedAt)

		if err != nil {
			return product, err
		}

		return product, err
	} else {
		return product, errors.New("NOT FOUND. ID = " + strconv.Itoa(int(id)))
	}
}

func (repository *productRepositoryImpl) FindAll(ctx context.Context) ([]entity.Product, error) {
	query := "SELECT id, name, price, stock, description, created_at FROM products"

	rows, err := repository.DB.QueryContext(ctx, query)

	if err != nil {
		return nil, err
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	defer rows.Close()

	var products []entity.Product

	for rows.Next() {
		product := entity.Product{}
		err := rows.Scan(&product.Id, &product.Name, &product.Price, &product.Stock, &product.Description, &product.CreatedAt)

		if err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	return products, nil
}

func NewProductRepository(db *sql.DB) ProductRepository {
	return &productRepositoryImpl{DB: db}
}
