package service

import (
	"errors"
	"unit-test/entity"
	"unit-test/repository"
)

type CategoryService struct {
	Repository repository.CategoryRepository
}

func (service CategoryService) Get(id string) (*entity.Category, error) {
	category := service.Repository.FindById(id)
	if category == nil {
		return nil, errors.New("Category Not Found")
	} else {
		return category, nil
	}
}

func (service CategoryService) Create(category entity.Category) error {
	if category.Name == "" {
		return errors.New("Category Name Must Not Be Empty")
	}
	return service.Repository.Create(category)
}

func (service CategoryService) Update(category entity.Category) error {
	existing := service.Repository.FindById(category.Id)

	if existing == nil {
		return errors.New("Category Not Found")
	}

	if category.Name == "" {
		return errors.New("Category Name Must Not Be Empty")
	}

	return service.Repository.Update(category)
}

func (service CategoryService) Delete(id string) error {
	existing := service.Repository.FindById(id)

	if existing == nil {
		return errors.New("Category Not Found")
	}

	return service.Repository.Delete(id)
}
