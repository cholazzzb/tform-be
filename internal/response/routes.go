package response

import (
	"github.com/gofiber/fiber/v2"
)

type Router struct {
	Handler *Handler
}

func NewRouter(handler *Handler) *Router {
	return &Router{
		Handler: handler,
	}
}

func (r *Router) RegisterRoutes(api fiber.Router) {
	v1 := api.Group("/v1")
	v1.Post("/responses", r.Handler.CreateResponse)
	v1.Post("/answers", r.Handler.CreateAnswer)
}
