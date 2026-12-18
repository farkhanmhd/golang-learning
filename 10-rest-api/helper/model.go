package helper

import (
	"farkhanmhd/rest-api/model/domain"
	"farkhanmhd/rest-api/model/web"
)

func ToCategoryResponse(category domain.Category) web.CategoryResponse {
	return web.CategoryResponse{
		Id:   category.Id,
		Name: category.Name,
	}
}
