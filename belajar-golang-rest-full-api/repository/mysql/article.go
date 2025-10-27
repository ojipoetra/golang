package mysql

import (
	"belajargolangrestfullapi/models"
	"context"
	"database/sql"
	"fmt"
)

type ArticleStore struct {
	db *sql.DB
}

func New(conn *sql.DB) *ArticleStore {
	return &ArticleStore{conn}
}

const queryGetAll = `SELECT id, title, content, create_at, update_at FROM articles`

func (r *ArticleStore) GetAll(ctx context.Context) ([]*models.Article, error) {
	var result []*models.Article
	rows, err := r.db.QueryContext(ctx, queryGetAll)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		t := models.Article{}
		err = rows.Scan(&t.ID, &t.Title, &t.Content, &t.CreateAt, &t.UpdateAt)
		if err != nil {
			return nil, err
		}
		result = append(result, &t)
	}
	return result, nil
}

const queryGetById = `SELECT id, title, content, create_at, update_at FROM articles WHERE id=?`

func (r *ArticleStore) GetByID(ctx context.Context, id int64) (*models.Article, error) {
	var result models.Article
	err := r.db.QueryRowContext(ctx, queryGetById, id).Scan(&result.ID, &result.Title, &result.Content, &result.CreateAt, &result.UpdateAt)
	if err != nil {
		return &result, err
	}
	return &result, nil
}

const queryUpdate = `UPDATE article SET title=?, content=?, update_at=? WHERE id=?`

func (r *ArticleStore) Update(ctx context.Context, article *models.Article) (*models.Article, error) {
	res, err := r.db.ExecContext(ctx, queryUpdate, article.Title, article.Content, article.UpdateAt, article.ID)
	if err != nil {
		return nil, err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	fmt.Printf("success update with affeccted %d rows\n", count)
	return article, nil
}

const queryInsert = `INSERT INTO articles(title, content, create_at, update_at) VALUES(?,?,?,?)`

func (r *ArticleStore) Store(ctx context.Context, article *models.Article) (int64, error) {
	res, err := r.db.ExecContext(ctx, queryInsert, article.Title, article.Content, article.CreateAt)
	if err != nil {
		return 0, err
	}
	lastId, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	fmt.Printf("success delete with lastId: %d", lastId)
	return lastId, nil
}

const queryDelete = `DELETE FROM article WHERE id=?`

func (r *ArticleStore) Delete(ctx context.Context, id int64) (bool, error) {
	_, err := r.db.ExecContext(ctx, queryDelete, id)
	if err != nil {
		return false, err
	}
	return true, nil
}
