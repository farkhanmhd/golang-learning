package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New(fiber.Config{
		IdleTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		ReadTimeout:  time.Second * 5,
	})

	app.Use("/api", func(c fiber.Ctx) error {
		fmt.Println("I'm middleware before processing request")
		err := c.Next()
		fmt.Println("I'm middleware after processing request")
		return err
	})

	app.Get("/hello", func(ctx fiber.Ctx) error {
		return ctx.SendString("Hello World")
	})

	app.Get("/api", func(ctx fiber.Ctx) error {
		return ctx.SendString("Hello World")
	})

	if fiber.IsChild() {
		fmt.Println("I'm a child process")
	} else {
		fmt.Println("I'm a parent process")
	}

	log.Fatal(app.Listen(":3000", fiber.ListenConfig{
		EnablePrefork: true,
	}))
}
