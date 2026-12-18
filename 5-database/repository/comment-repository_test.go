package repository

import (
	"context"
	"fmt"
	golang_database "golang-database"
	"golang-database/entity"
	"testing"
)

func TestCommentInsert(t *testing.T) {
	commentRepository := NewCommentRepository(golang_database.DB)

	comment := entity.Comment{
		Email:   "repository@test.com",
		Comment: "Test repo",
	}
	result, err := commentRepository.Insert(context.Background(), comment)

	if err != nil {
		panic("err")
	}

	fmt.Println(result)
}

func TestFindById(t *testing.T) {
	commentRepository := NewCommentRepository(golang_database.DB)

	comment, err := commentRepository.FindById(context.Background(), 34)

	if err != nil {
		panic(err)
	}

	fmt.Println(comment)
}

func TestFindAll(t *testing.T) {
	commentRepository := NewCommentRepository(golang_database.DB)

	comments, err := commentRepository.FindAll(context.Background())
	if err != nil {
		panic(err)
	}

	for _, c := range comments {
		fmt.Println(c)
	}
}
