package main

import (
	"farkhanmhd/rest-api/helper"
	"farkhanmhd/rest-api/middleware"
	"fmt"
	"net/http"
)

func NewServer(corsMiddleware *middleware.CorsMiddleware) *http.Server {
	return &http.Server{
		Addr:    "localhost:3001",
		Handler: corsMiddleware,
	}
}

func main() {
	server := InitServer()
	fmt.Println("Server is now running")
	err := server.ListenAndServe()
	helper.PanicIfError(err)
}
