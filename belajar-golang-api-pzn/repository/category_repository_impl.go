package repository

import (
	"belajar-golang-api-pzn/helper"
	"belajar-golang-api-pzn/model/domain"
	"context"
	"database/sql"
	"errors"
)

type CategoryRepositoryImpl struct {
}

func (repository *CategoryRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category {
	query := "insert into category(name) values(?)"
	result, err := tx.ExecContext(ctx, query, category.Name)
	helper.PanicError(err)
	id, err := result.LastInsertId()
	helper.PanicError(err)
	category.Id = id
	return category
}

func (repository *CategoryRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category {
	query := "update category set name = ? where id = ?"
	_, err := tx.ExecContext(ctx, query, category.Name, category.Id)
	helper.PanicError(err)
	return category
}

func (repository *CategoryRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, category domain.Category) {
	query := "delete from category where id = ?"
	_, err := tx.ExecContext(ctx, query, category.Id)
	helper.PanicError(err)
}

func (repository *CategoryRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, categoryId int64) (domain.Category, error) {
	query := "select id, name from category where id = ?"
	rows, err := tx.QueryContext(ctx, query, categoryId)
	helper.PanicError(err)
	defer rows.Close()
	category := domain.Category{}
	if rows.Next() {
		err = rows.Scan(&category.Id, &category.Name)
		helper.PanicError(err)
		return category, nil
	} else {
		return category, errors.New("category not found")
	}

}

func (repository *CategoryRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx) []domain.Category {
	query := "select id, name from category"
	rows, err := tx.QueryContext(ctx, query)
	helper.PanicError(err)
	defer rows.Close()
	var categories []domain.Category
	for rows.Next() {
		categoryItem := domain.Category{}
		err := rows.Scan(&categoryItem.Id, &categoryItem.Name)
		helper.PanicError(err)
		categories = append(categories, categoryItem)
	}
	return categories
}
