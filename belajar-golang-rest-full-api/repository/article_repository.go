package repository

import (
	"belajargolangrestfullapi/models"
	"context"
)

type ArticleRepository interface {
	GetAll(ctx context.Context) (*models.Article, error)
	GetById(ctx context.Context, id int64) (*models.Article, error)
	Update(ctx context.Context, article *models.Article) (*models.Article, error)
	Store(ctx context.Context, article *models.Article) (int64, error)
	Delete(ctx context.Context, id int64) (bool, error)
}
