package service

import (
	"belajar-golang-api-pzn/helper"
	"belajar-golang-api-pzn/model/domain"
	"belajar-golang-api-pzn/model/web"
	"belajar-golang-api-pzn/repository"
	"context"
	"database/sql"
)

type CategoryServiceImpl struct {
	CategoryRepository repository.CategoryRepository
	DB                 *sql.DB
}

func (service *CategoryServiceImpl) Create(ctx context.Context, request web.CategoryCreateRequest) web.CategoryResponse {
	tx, err := service.DB.Begin()
	helper.PanicError(err)
	defer helper.CommitRollback(tx)
	category := domain.Category{
		Name: request.Name,
	}
	category = service.CategoryRepository.Save(ctx, tx, category)
	return helper.ToCategoryResponse(category)
}

func (service *CategoryServiceImpl) Update(ctx context.Context, request web.CategoryUpdateRequest) web.CategoryResponse {
	tx, err := service.DB.Begin()
	helper.PanicError(err)
	defer helper.CommitRollback(tx)
	category, err := service.CategoryRepository.FindById(ctx, tx, int64(request.Id))
	helper.PanicError(err)
	category.Name = request.Name
	category = service.CategoryRepository.Update(ctx, tx, category)
	return helper.ToCategoryResponse(category)
}
func (service *CategoryServiceImpl) Delete(ctx context.Context, categoryId int) {
	tx, err := service.DB.Begin()
	helper.PanicError(err)
	defer helper.CommitRollback(tx)
	category, err := service.CategoryRepository.FindById(ctx, tx, int64(categoryId))
	helper.PanicError(err)
	service.CategoryRepository.Delete(ctx, tx, category)
}
func (service *CategoryServiceImpl) FineById(ctx context.Context, categoryId int) web.CategoryResponse {
	tx, err := service.DB.Begin()
	helper.PanicError(err)
	defer helper.CommitRollback(tx)
	category, err := service.CategoryRepository.FindById(ctx, tx, int64(categoryId))
	helper.PanicError(err)
	return helper.ToCategoryResponse(category)
}

func (service *CategoryServiceImpl) FindAll(ctx context.Context) []web.CategoryResponse {
	tx, err := service.DB.Begin()
	helper.PanicError(err)
	defer helper.CommitRollback(tx)
	service.CategoryRepository.FindAll(ctx, tx)
	categories := service.CategoryRepository.FindAll(ctx, tx)
	var CategoryResponses []web.CategoryResponse
	for _, category := range categories {
		CategoryResponses = append(CategoryResponses, helper.ToCategoryResponse(category))
	}
	return CategoryResponses
}
