package repository

import (
	belajargolangdatabase "belajar-golang-databse"
	"belajar-golang-databse/entity"
	"context"
	"fmt"
	"testing"
)

func TestCommentInsert(t *testing.T) {
	CommentRepository := NewCommentRepositoryImp(belajargolangdatabase.GetConnection())
	ctx := context.Background()
	comment := entity.Comment{
		Email:   "repository@gmail.com",
		Comment: "Test comment repository",
	}

	result, err := CommentRepository.Insert(ctx, comment)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(result)
}

func TestFindById(t *testing.T) {
	CommentRepository := NewCommentRepositoryImp(belajargolangdatabase.GetConnection())
	comment, err := CommentRepository.FindById(context.Background(), 41)
	if err != nil {
		panic(err)
	}
	fmt.Println(comment)
}

func TestFindALL(t *testing.T) {
	CommentRepository := NewCommentRepositoryImp(belajargolangdatabase.GetConnection())
	comments, err := CommentRepository.FindAll(context.Background())
	if err != nil {
		panic(err)
	}
	for _, comment := range comments {
		fmt.Println(comment)
	}
}
