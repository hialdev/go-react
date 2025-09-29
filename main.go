package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Done      bool   `json:"done"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func main() {
	fmt.Println("Hello wold")

	app := fiber.New()

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	todos := []Todo{}

	var x int = 5
	var p *int = &x

	fmt.Printf("Value of x: %v\n, and address of x: %v\n", x, p)

	app.Get("/api/todos", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"message": "Todo fetched successfully",
			"data":    todos,
		})
	})

	// Create Todo
	app.Post("/api/todos", func(c *fiber.Ctx) error {
		todo := &Todo{}
		if err := c.BodyParser(todo); err != nil {
			return err
		}

		if todo.Body == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Body is required",
			})
		}

		todo.ID = len(todos) + 1
		todo.CreatedAt = time.Now().Format(time.RFC3339)
		todo.UpdatedAt = time.Now().Format(time.RFC3339)
		todos = append(todos, *todo)

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"message": "Todo created successfully",
			"data":    todo,
		})
	})

	// Update Todo
	app.Patch("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		for i, todo := range todos {
			if fmt.Sprint(todo.ID) == id {
				todos[i].Done = true
				return c.Status(fiber.StatusOK).JSON(fiber.Map{
					"success": true,
					"message": "Todo updated successfully",
					"data":    todos[i],
				})
			}
		}

		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Todo not found",
			"data":    nil,
		})
	})

	//Delete Todo
	app.Delete("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		for i, todo := range todos {
			if fmt.Sprint(todo.ID) == id {
				todos = append(todos[:i], todos[i+1:]...)

				return c.Status(fiber.StatusOK).JSON(fiber.Map{
					"success": true,
					"message": "Todo deleted successfully",
					"data":    todos,
				})
			}
		}

		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Todo not found",
			"data":    nil,
		})
	})

	log.Fatal(app.Listen(":" + os.Getenv("PORT")))
}
