package repository

import (
	"context"
	"database/sql"
	"errors"
	"farkhanmhd/rest-api/helper"
	"farkhanmhd/rest-api/model/domain"
)

type CategoryRepositoryImpl struct{}

func NewCategoryRepository() *CategoryRepositoryImpl {
	return &CategoryRepositoryImpl{}
}

// Delete implements [CategoryRepository].
func (repository *CategoryRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, category domain.Category) {
	query := "delete from category where id = ?"
	_, err := tx.ExecContext(ctx, query, category.Id)

	helper.PanicIfError(err)
}

// FindAll implements [CategoryRepository].
func (repository *CategoryRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx) []domain.Category {
	query := "select id, name from category"
	rows, err := tx.QueryContext(ctx, query)

	helper.PanicIfError(err)
	defer rows.Close()
	helper.PanicIfError(rows.Err())

	var categories []domain.Category
	for rows.Next() {
		category := domain.Category{}
		rows.Scan(&category.Id, &category.Name)
		categories = append(categories, category)
	}

	return categories
}

// FindById implements [CategoryRepository].
func (repository *CategoryRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, categoryId int) (domain.Category, error) {
	query := "select id, name from category where id = ?"
	rows, err := tx.QueryContext(ctx, query, categoryId)

	helper.PanicIfError(err)
	defer rows.Close()

	category := domain.Category{}
	if rows.Next() {
		err := rows.Scan(&category.Id, &category.Name)
		helper.PanicIfError(err)
		return category, nil
	} else {
		return category, errors.New("Category Not Found")
	}

}

// Save implements [CategoryRepository].
func (repository *CategoryRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category {
	query := "insert into category(name) values (?)"
	result, err := tx.ExecContext(ctx, query, category.Name)

	helper.PanicIfError(err)

	id, err := result.LastInsertId()

	helper.PanicIfError(err)

	category.Id = int(id)
	return category
}

// Update implements [CategoryRepository].
func (repository *CategoryRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category {
	query := "update category set name = ? where id = ?"
	_, err := tx.ExecContext(ctx, query, category.Name, category.Id)

	helper.PanicIfError(err)

	return category
}
