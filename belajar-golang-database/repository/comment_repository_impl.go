package repository

import (
	"belajar-golang-databse/entity"
	"context"
	"database/sql"
	"errors"
	"strconv"
)

type CommentRepositoryImp struct {
	Db *sql.DB
}

func NewCommentRepositoryImp(db *sql.DB) CommentRepository {
	return &CommentRepositoryImp{Db: db}
}

func (repository *CommentRepositoryImp) Insert(ctx context.Context, comment entity.Comment) (entity.Comment, error) {
	query := "INSERT INTO comments(email, comment) VALUES(?,?)"
	result, err := repository.Db.ExecContext(ctx, query, comment.Email, comment.Comment)
	if err != nil {
		return comment, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return comment, err
	}
	comment.Id = int32(id)
	return comment, nil
}

func (repository *CommentRepositoryImp) FindById(ctx context.Context, id int32) (entity.Comment, error) {
	query := "SELECT id, email, comment FROM comments WHERE id = ? LIMIT 1"
	rows, err := repository.Db.QueryContext(ctx, query, id)
	comment := entity.Comment{}
	if err != nil {
		return comment, err
	}
	defer rows.Close()
	if rows.Next() { // jika ada data
		err = rows.Scan(&comment.Id, &comment.Email, &comment.Comment)
		if err != nil {
			return comment, nil
		}
	} else { // jika tidak ada data
		return comment, errors.New("Id " + strconv.Itoa(int(id)) + " Not Found")

	}
	return comment, nil
}

func (repository *CommentRepositoryImp) FindAll(ctx context.Context) ([]entity.Comment, error) {
	query := "SELECT id, email, comment FROM comments"
	rows, err := repository.Db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var comments []entity.Comment
	for rows.Next() {
		comment := entity.Comment{}
		rows.Scan(&comment.Id, &comment.Email, &comment.Comment)
		comments = append(comments, comment)
	}
	return comments, nil
}
