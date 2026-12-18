//go:build wireinject
// +build wireinject

package main

import (
	"farkhanmhd/rest-api/app"
	"farkhanmhd/rest-api/controller"
	"farkhanmhd/rest-api/middleware"
	"farkhanmhd/rest-api/repository"
	"farkhanmhd/rest-api/service"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/wire"
)

var categorySet = wire.NewSet(
	repository.NewCategoryRepository,
	wire.Bind(new(repository.CategoryRepository), new(*repository.CategoryRepositoryImpl)),
	service.NewCategoryService,
	wire.Bind(new(service.CategoryService), new(*service.CategoryServiceImpl)),
	controller.NewCategoryController,
	wire.Bind(new(controller.CategoryController), new(*controller.CategoryControllerImpl)),
)

func InitServer() *http.Server {
	wire.Build(
		app.NewDB,
		validator.New,
		wire.Value([]validator.Option{}),
		categorySet,
		app.NewRouter,
		wire.Bind(new(http.Handler), new(*middleware.AuthMiddleware)),
		middleware.NewAuthMiddleware,
		middleware.NewCorsMiddleware,
		NewServer,
	)

	return nil
}
