package tests

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/client"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/gofiber/template/mustache/v3"
	"github.com/stretchr/testify/assert"
)

var engine = mustache.New("../template", ".mustache")

var app = fiber.New(fiber.Config{
	Views: engine,
	ErrorHandler: func(c fiber.Ctx, err error) error {
		c.Status(fiber.StatusInternalServerError)
		return c.SendString(fmt.Sprintf("Error: %s", err.Error()))
	},
})

func TestRoutingHelloWorld(t *testing.T) {
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello World")
	})

	req := httptest.NewRequest("GET", "/", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello World", string(bytes))
}

func TestCtx(t *testing.T) {
	app.Get("/hello", func(c fiber.Ctx) error {
		name := c.Query("name", "Guest")
		return c.SendString("Hello " + name)
	})

	req := httptest.NewRequest("GET", "/hello", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello Guest", string(bytes))

	req = httptest.NewRequest("GET", "/hello?name=Farkhan", nil)
	res, err = app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err = io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello Farkhan", string(bytes))
}

func TestHttpRequest(t *testing.T) {
	app.Get("/request", func(c fiber.Ctx) error {
		first := c.Get("firstname")
		last := c.Cookies("lastname")
		return c.SendString(fmt.Sprintf("Hello %s %s", first, last))
	})

	req := httptest.NewRequest("GET", "/request", nil)
	req.Header.Set("firstname", "rick")
	req.AddCookie(&http.Cookie{Name: "lastname", Value: "astley"})
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello rick astley", string(bytes))
}

func TestRouteParameter(t *testing.T) {
	app.Get("/users/:userId/orders/:orderId", func(c fiber.Ctx) error {
		userId := c.Params("userId")
		orderId := c.Params("orderId")
		return c.SendString(fmt.Sprintf("Get Order %s from user %s", orderId, userId))
	})

	req := httptest.NewRequest("GET", "/users/rick/orders/69", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Get Order 69 from user rick", string(bytes))
}

func TestFormRequest(t *testing.T) {
	app.Post("/hello", func(c fiber.Ctx) error {
		name := c.FormValue("name")
		return c.SendString(fmt.Sprintf("Hello %s", name))
	})

	body := strings.NewReader("name=rick")
	req := httptest.NewRequest("POST", "/hello", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello rick", string(bytes))
}

//go:embed source/example.txt
var exampleFile []byte

func TestFormUpload(t *testing.T) {
	app.Post("/upload", func(c fiber.Ctx) error {
		file, err := c.FormFile("file")
		if err != nil {
			return err
		}

		err = c.SaveFile(file, "./target/"+file.Filename)

		return c.SendString("Upload Success")
	})

	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	file, err := writer.CreateFormFile("file", "example.txt")
	assert.Nil(t, err)
	file.Write(exampleFile)
	writer.Close()

	req := httptest.NewRequest("POST", "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Upload Success", string(bytes))
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func TestRequestBody(t *testing.T) {
	app.Post("/login", func(c fiber.Ctx) error {
		body := c.Body()
		req := new(LoginRequest)
		err := json.Unmarshal(body, req)
		if err != nil {
			return err
		}

		return c.SendString(fmt.Sprintf("Hello %s", req.Username))
	})

	body := strings.NewReader(`{"username":"Rick","password":"rahasia"}`)
	req := httptest.NewRequest("POST", "/login", body)
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello Rick", string(bytes))
}

type RegisterRequest struct {
	Username string `json:"username" xml:"username" form:"username"`
	Password string `json:"password" xml:"password" form:"password"`
	Name     string `json:"name" xml:"name" form:"name"`
}

func TestBodyParser(t *testing.T) {
	app.Post("/register", func(c fiber.Ctx) error {
		var payload RegisterRequest
		err := c.Bind().Body(&payload)
		if err != nil {
			return err
		}

		return c.SendString(fmt.Sprintf("Register Success %s", payload.Username))
	})
}

func TestBodyParserJSON(t *testing.T) {
	TestBodyParser(t)

	body := strings.NewReader(`{"username":"Rick","password":"rahasia","name":"Rick"}`)
	req := httptest.NewRequest("POST", "/register", body)
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Register Success Rick", string(bytes))

}

func TestBodyParserForm(t *testing.T) {
	TestBodyParser(t)

	body := strings.NewReader(`username=Rick&password=rahasia&name=rick+astley`)
	req := httptest.NewRequest("POST", "/register", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Register Success Rick", string(bytes))

}

func TestBodyParserXML(t *testing.T) {
	TestBodyParser(t)

	body := strings.NewReader(
		`
			<RegisterRequest>
				<username>Rick</username>
				<password>rahasia</password>
				<name>Rick Astley</name>
			</RegisterRequest>
		`)
	req := httptest.NewRequest("POST", "/register", body)
	req.Header.Set("Content-Type", "application/xml")
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Register Success Rick", string(bytes))
}

func TestResponseJSON(t *testing.T) {
	app.Get("/user", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"username": "rick",
			"name":     "Rick Astley",
		})
	})

	req := httptest.NewRequest("GET", "/user", nil)
	req.Header.Set("Accept", "application/json")
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, `{"name":"Rick Astley","username":"rick"}`, string(bytes))
}

func TestDownloadFile(t *testing.T) {
	app.Get("/download", func(c fiber.Ctx) error {
		return c.Download("./source/example.txt", "example.txt")
	})

	req := httptest.NewRequest("GET", "/download", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)
	assert.Equal(t, `attachment; filename="example.txt"`, res.Header.Get("Content-Disposition"))

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "This is sample file for upload", string(bytes))
}

func TestRoutingGroup(t *testing.T) {
	helloWorld := func(c fiber.Ctx) error {
		return c.SendString("Hello world")
	}

	api := app.Group("/api")
	api.Get("/hello", helloWorld)
	api.Get("/world", helloWorld)

	web := app.Group("/web")
	web.Get("/hello", helloWorld)
	web.Get("/world", helloWorld)

	req := httptest.NewRequest("GET", "/api/hello", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello world", string(bytes))
}

func TestStatic(t *testing.T) {
	app.Get("/public/*", static.New("./source"))

	req := httptest.NewRequest("GET", "/public/example.txt", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "This is sample file for upload", string(bytes))
}

func TestErrorHandling(t *testing.T) {
	app.Get("/error", func(c fiber.Ctx) error {
		return errors.New("Ups")
	})

	req := httptest.NewRequest("GET", "/error", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 500, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Error: Ups", string(bytes))
}

func TestView(t *testing.T) {
	app.Get("/view", func(c fiber.Ctx) error {
		return c.Render("index", fiber.Map{
			"title":   "Hello Title",
			"header":  "Hello Header",
			"content": "Hello Content",
		})
	})

	req := httptest.NewRequest("GET", "/view", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Contains(t, string(bytes), "Hello Title")
	assert.Contains(t, string(bytes), "Hello Header")
	assert.Contains(t, string(bytes), "Hello Content")
}

func TestClient(t *testing.T) {
	cc := client.New()
	res, err := cc.Get("https://example.com")
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode())
	assert.Contains(t, res.String(), "example")
	fmt.Println(res.String())
}
