package service

import (
	"errors"
	"testing"
	"unit-test/entity"
	"unit-test/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var categoryRepository = &repository.CategoryRepositoryMock{Mock: mock.Mock{}}
var categoryService = CategoryService{Repository: categoryRepository}

func TestCategoryService_GetNotFound(t *testing.T) {
	categoryRepository.Mock.On("FindById", "1").Return(nil)

	category, err := categoryService.Get("1")
	assert.Nil(t, category)
	assert.NotNil(t, err)
}

func TestCategoryService_GetSuccess(t *testing.T) {
	category := entity.Category{
		Id:   "2",
		Name: "Laptop",
	}
	categoryRepository.Mock.On("FindById", "2").Return(category)
	result, err := categoryService.Get("2")
	assert.Nil(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, category.Id, result.Id)
	assert.Equal(t, category.Name, result.Name)
}

func TestCategoryService_CreateFail(t *testing.T) {
	category := entity.Category{
		Id:   "3",
		Name: "",
	}

	categoryRepository.Mock.On("Create", category).Return(errors.New("Create Error"))
	err := categoryService.Create(category)
	assert.NotNil(t, err)
}

func TestCategoryService_CreateSuccess(t *testing.T) {
	category := entity.Category{
		Id:   "3",
		Name: "New Category",
	}

	categoryRepository.Mock.On("Create", category).Return(nil)
	err := categoryService.Create(category)
	assert.Nil(t, err)
}

func TestCategoryService_UpdateNotFound(t *testing.T) {
	category := entity.Category{
		Id:   "3",
		Name: "",
	}

	categoryRepository.Mock.On("FindById", "3").Return(nil)

	err := categoryService.Update(category)
	assert.NotNil(t, err)
}

func TestCategoryService_UpdateFail(t *testing.T) {
	category := entity.Category{
		Id:   "3",
		Name: "",
	}

	categoryRepository.Mock.On("FindById", "3").Return(category)
	categoryRepository.Mock.On("Update", category).Return(errors.New("Update Error"))
	err := categoryService.Update(category)
	assert.NotNil(t, err)
}

func TestCategoryService_UpdateSuccess(t *testing.T) {
	category := entity.Category{
		Id:   "3",
		Name: "New Category",
	}

	categoryRepository.Mock.On("FindById", "3").Return(category)
	categoryRepository.Mock.On("Update", category).Return(nil)

	err := categoryService.Update(category)
	assert.Nil(t, err)
}

func TestCategoryService_DeleteFail(t *testing.T) {
	categoryRepository.Mock.On("FindById", "3").Return(nil)

	err := categoryService.Delete("3")
	assert.NotNil(t, err)
}

func TestCategoryService_DeleteSuccess(t *testing.T) {
	category := entity.Category{
		Id:   "3",
		Name: "New Category",
	}

	categoryRepository.Mock.On("FindById", category.Id).Return(category)
	categoryRepository.Mock.On("Delete", category.Id).Return(nil)

	err := categoryService.Delete(category.Id)
	assert.Nil(t, err)
}
