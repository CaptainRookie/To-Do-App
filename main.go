package main

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// Task represents a to-do item
type Task struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

// In-memory storage for tasks
var tasks []Task
var nextID = 1

func main() {
	// Create a new Fiber instance
	app := fiber.New(fiber.Config{
		AppName: "To-Do CLI App v1.0.0",
	})

	// Routes
	app.Get("/", getHome)
	app.Get("/tasks", getAllTasks)
	app.Get("/tasks/:id", getTask)
	app.Post("/tasks", createTask)
	app.Put("/tasks/:id", updateTask)
	app.Delete("/tasks/:id", deleteTask)
	app.Patch("/tasks/:id/complete", toggleTaskCompletion)

	// Start server
	log.Println("🚀 Server starting on http://localhost:3000")
	log.Fatal(app.Listen(":3000"))
}

// getHome returns welcome message
func getHome(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "Welcome to To-Do CLI App API",
		"version": "1.0.0",
		"endpoints": fiber.Map{
			"GET /tasks":                "Get all tasks",
			"GET /tasks/:id":            "Get a specific task",
			"POST /tasks":               "Create a new task",
			"PUT /tasks/:id":            "Update a task",
			"DELETE /tasks/:id":         "Delete a task",
			"PATCH /tasks/:id/complete": "Toggle task completion status",
		},
	})
}

// getAllTasks returns all tasks
func getAllTasks(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"success": true,
		"data":    tasks,
		"count":   len(tasks),
	})
}

// getTask returns a specific task by ID
func getTask(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid task ID",
		})
	}

	for _, task := range tasks {
		if task.ID == id {
			return c.JSON(fiber.Map{
				"success": true,
				"data":    task,
			})
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"success": false,
		"error":   "Task not found",
	})
}

// createTask creates a new task
func createTask(c *fiber.Ctx) error {
	task := new(Task)

	if err := c.BodyParser(task); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	if task.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Task title is required",
		})
	}

	task.ID = nextID
	nextID++
	tasks = append(tasks, *task)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Task created successfully",
		"data":    task,
	})
}

// updateTask updates an existing task
func updateTask(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid task ID",
		})
	}

	updatedTask := new(Task)
	if err := c.BodyParser(updatedTask); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	for i, task := range tasks {
		if task.ID == id {
			if updatedTask.Title != "" {
				tasks[i].Title = updatedTask.Title
			}
			if updatedTask.Description != "" {
				tasks[i].Description = updatedTask.Description
			}
			tasks[i].Completed = updatedTask.Completed

			return c.JSON(fiber.Map{
				"success": true,
				"message": "Task updated successfully",
				"data":    tasks[i],
			})
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"success": false,
		"error":   "Task not found",
	})
}

// deleteTask deletes a task by ID
func deleteTask(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid task ID",
		})
	}

	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return c.JSON(fiber.Map{
				"success": true,
				"message": "Task deleted successfully",
			})
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"success": false,
		"error":   "Task not found",
	})
}

// toggleTaskCompletion toggles the completion status of a task
func toggleTaskCompletion(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid task ID",
		})
	}

	for i, task := range tasks {
		if task.ID == id {
			tasks[i].Completed = !tasks[i].Completed
			return c.JSON(fiber.Map{
				"success": true,
				"message": "Task completion status toggled",
				"data":    tasks[i],
			})
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"success": false,
		"error":   "Task not found",
	})
}
