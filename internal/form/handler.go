package form

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"github.com/cholazzzb/tform-be/pkg/logger"

	customresponse "github.com/cholazzzb/tform-be/pkg/custom-response"
	customvalidator "github.com/cholazzzb/tform-be/pkg/custom-validator"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service) *Handler {
	sublogger := logger.Get().With(slog.String("domain", "form"), slog.String("layer", "handler"))

	return &Handler{
		service: service,
		logger:  sublogger,
	}
}

func (h *Handler) CreateForm(c *fiber.Ctx) error {
	userID, ok, resFactory := customvalidator.CheckUserID(c, h.logger)
	if !ok {
		return resFactory.Create()
	}

	req := new(CreateFormCommand)
	ok, resFactory = customvalidator.CheckReqBodySchema(c, req)
	if !ok {
		return resFactory.Create()
	}

	err := h.service.CreateForm(c.Context(), userID, *req)
	if err != nil {
		return customresponse.InternalServerError(c)
	}

	return customresponse.Ok(c, nil)
}

func (h *Handler) GetListForm(c *fiber.Ctx) error {
	userID, ok, resFactory := customvalidator.CheckUserID(c, h.logger)
	if !ok {
		return resFactory.Create()
	}

	queryParams := &GetListFormQueryParams{
		Limit:  10,
		Cursor: "",
	}
	if c.Query("limit") != "" || c.Query("cursor") != "" {
		queryParams = new(GetListFormQueryParams)
	}
	ok, resFactory = customvalidator.CheckQueryParams(c, queryParams)
	if !ok {
		return resFactory.Create()
	}

	list, err := h.service.GetListForm(c.Context(), userID, *queryParams)
	if err != nil {
		return customresponse.InternalServerError(c)
	}

	return customresponse.Ok(c, list)
}
