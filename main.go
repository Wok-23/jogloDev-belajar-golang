package main

import (
	"fmt"
	"go-fiber-gorm/database"
	"go-fiber-gorm/database/migration"
	"go-fiber-gorm/route"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.DatabaseInit()
	migration.RunMigration()

	app := fiber.New()
	fmt.Println("Server running")

	route.RouteInit(app)

	app.Listen(":3000")
}
