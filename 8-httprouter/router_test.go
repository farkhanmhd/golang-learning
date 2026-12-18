package main

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
)

//go:embed resources
var resources embed.FS

func TestRouter(t *testing.T) {
	router := httprouter.New()

	dir, _ := fs.Sub(resources, "resources")
	router.ServeFiles("/files/*filepath", http.FS(dir))

	router.PanicHandler = func(w http.ResponseWriter, r *http.Request, i any) {
		fmt.Fprintf(w, "Panic: %v", i)
	}

	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Route Not Found")
	})

	router.MethodNotAllowed = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "This Method is not Allowed")
	})

	router.GET("/", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		fmt.Fprint(w, "Hello World")
	})
	router.GET("/products/:id", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		fmt.Fprint(w, p.ByName("id"))
	})
	router.GET("/products/:id/items/:itemId", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		id := p.ByName("id")
		itemId := p.ByName("itemId")
		fmt.Fprintf(w, "%s, %s", id, itemId)
	})
	router.GET("/images/*image", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		image := p.ByName("image")
		fmt.Fprint(w, image)
	})
	router.GET("/panic", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		panic("Panic handler test")
	})

	router.POST("/not-allowed", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		fmt.Fprint(w, "Not Allowed")
	})

	testCases := []struct {
		Name     string
		Endpoint string
		Expect   string
		Method   string
	}{
		{
			Name:     "It should return Hello World",
			Endpoint: "http://localhost:8080/",
			Expect:   "Hello World",
			Method:   "GET",
		},
		{
			Name:     "It should return Product ID",
			Endpoint: "http://localhost:8080/products/123",
			Expect:   "123",
			Method:   "GET",
		},
		{
			Name:     "It should return Product ID and Item ID",
			Endpoint: "http://localhost:8080/products/123/items/456",
			Expect:   "123, 456",
			Method:   "GET",
		},
		{
			Name:     "It should catch all params",
			Endpoint: "http://localhost:8080/images/small/profile.png",
			Expect:   "/small/profile.png",
			Method:   "GET",
		},
		{
			Name:     "It should show Hello HttpRouter",
			Endpoint: "http://localhost:8080/files/hello.txt",
			Expect:   "Hello HttpRouter",
			Method:   "GET",
		},
		{
			Name:     "It should show goodbye",
			Endpoint: "http://localhost:8080/files/goodbye.txt",
			Expect:   "goodbye",
			Method:   "GET",
		},
		{
			Name:     "It should handle panic",
			Endpoint: "http://localhost:8080/panic",
			Expect:   "Panic: Panic handler test",
			Method:   "GET",
		},
		{
			Name:     "It should return Route Not Found",
			Endpoint: "http://localhost:8080/404",
			Expect:   "Route Not Found",
			Method:   "GET",
		},
		{
			Name:     "It should return 'This Method is not Allowed'",
			Endpoint: "http://localhost:8080/not-allowed",
			Expect:   "This Method is not Allowed",
			Method:   "GET",
		},
	}

	for _, test := range testCases {
		t.Run(test.Name, func(t *testing.T) {
			request := httptest.NewRequest(test.Method, test.Endpoint, nil)
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			response := recorder.Result()
			body, _ := io.ReadAll(response.Body)
			assert.Equal(t, test.Expect, string(body))
		})
	}
}
