package main

import (
	"db-repli/single-leader/config"
	"log"
	"os"
	"time"
	_ "github.com/lib/pq"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

type User struct {
	ID   int64    `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
}

var dbs *config.DBs

func main() {
	err := godotenv.Load()	
	if err != nil {
		log.Fatal(err)
	}

	leaderDSN := os.Getenv("LEADER_DB")
	followerDSN := os.Getenv("FOLLOWER_DB")

	dbs = config.InitDB(leaderDSN, followerDSN)

	app := fiber.New()

	api := app.Group("/api")

	api.Post("/users/create", createUser())
	api.Get("/users", getUser())

	if err := app.Listen(":8000"); err != nil {
		log.Fatalf("failed to run server on port 8000: %v", err)
	}
}

func createUser() fiber.Handler {
	return func(ctx *fiber.Ctx) error  {
		var req struct {
			Name string `json:"name"`
		}
		if err := ctx.BodyParser(&req); err != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "failed",
				"message": "req body",
			})
		}

		_, err := dbs.Leader.Exec("INSERT INTO users(id, name) values($1, $2)", time.Now().UnixMilli(), req.Name)
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status": "failed",
				"message": "failed to create a new user",
			})
		}
		
		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "success",
			"message":"create a new user",
		})
	}
}

func getUser() fiber.Handler {
	return func(ctx *fiber.Ctx) error  {
		var users []User 

		err := dbs.Follower.Select(&users, "SELECT * FROM users")
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status": "failed",
				"message": "failed to fetch users",
			})
		}

		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
			"status": "success",
			"data": users,
		})
	}
}