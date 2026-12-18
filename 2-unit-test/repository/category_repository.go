package repository

import "unit-test/entity"

type CategoryRepository interface {
	FindById(id string) *entity.Category
	Create(category entity.Category) error
	Update(category entity.Category) error
	Delete(id string) error
}
