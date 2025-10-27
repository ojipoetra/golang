package helper

import (
	"belajar-golang-api-pzn/model/domain"
	"belajar-golang-api-pzn/model/web"
)

func ToCategoryResponse(category domain.Category) web.CategoryResponse {
	return web.CategoryResponse{
		Id:   int(category.Id),
		Name: category.Name,
	}

}
