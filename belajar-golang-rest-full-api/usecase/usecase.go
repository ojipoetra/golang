package usecase

import (
	"belajargolangrestfullapi/models"
	"context"
)

type ArticleUseCase interface {
	// Define methods that the ArticleUseCase should implement
	GetAll(ctx context.Context) ([]models.ArticleResponse, error)
	GetById(ctx context.Context, id int64) (models.Article, error)
}
