package response

import "github.com/gofiber/fiber/v2"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) CreateResponse(c *fiber.Ctx) error {
	return nil
}

func (h *Handler) CreateAnswer(c *fiber.Ctx) error {
	return nil
}
