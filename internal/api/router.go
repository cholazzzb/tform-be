package api

import (
	"github.com/gofiber/fiber/v2"

	"github.com/cholazzzb/tform-be/internal/config"
	"github.com/cholazzzb/tform-be/internal/middleware"
)

type Router interface {
	RegisterRoutes(api fiber.Router)
}

func SetupRoutes(app *fiber.App, deps *Dependencies) {
	apiGroup := app.Group("/api")
	protectApi := apiGroup.Use(middleware.MagicLinkAuthMiddleware(config.ENV.SUPABASE_PROJECT_ID, config.ENV.SUPABASE_ANON_KEY))

	deps.Response.RegisterRoutes(protectApi)
	deps.Form.RegisterRoutes(protectApi)
}
