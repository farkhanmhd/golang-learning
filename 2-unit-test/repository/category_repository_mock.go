package repository

import (
	"unit-test/entity"

	"github.com/stretchr/testify/mock"
)

type CategoryRepositoryMock struct {
	Mock mock.Mock
}

func (repository *CategoryRepositoryMock) FindById(id string) *entity.Category {
	arguments := repository.Mock.Called(id)
	if arguments.Get(0) == nil {
		return nil
	} else {
		category := arguments.Get(0).(entity.Category)
		return &category
	}
}

func (repository *CategoryRepositoryMock) Create(category entity.Category) error {
	arguments := repository.Mock.Called(category)
	if arguments.Get(0) == nil {
		return nil
	} else {
		return arguments.Get(0).(error)
	}
}

func (repository *CategoryRepositoryMock) Update(category entity.Category) error {
	arguments := repository.Mock.Called(category)
	if arguments.Get(0) == nil {
		return nil
	} else {
		return arguments.Get(0).(error)
	}
}

func (repository *CategoryRepositoryMock) Delete(id string) error {
	arguments := repository.Mock.Called(id)
	if arguments.Get(0) == nil {
		return nil
	} else {
		return arguments.Get(0).(error)
	}
}
