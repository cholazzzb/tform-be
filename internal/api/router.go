package api

import (
	"github.com/gofiber/fiber/v2"
)

type Router interface {
	RegisterRoutes(api fiber.Router)
}

func SetupRoutes(app *fiber.App, deps *Dependencies) {
	apiGroup := app.Group("/api")

	deps.Response.RegisterRoutes(apiGroup)
}
