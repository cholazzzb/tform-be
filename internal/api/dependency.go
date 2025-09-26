package api

import (
	"github.com/cholazzzb/tform-be/internal/db"
	"github.com/cholazzzb/tform-be/internal/form"
	"github.com/cholazzzb/tform-be/internal/response"
)

type Dependencies struct {
	Response *response.Router
	Form     *form.Router
}

func NewDependencies(db *db.SqlRepository) *Dependencies {
	responseRepo := response.NewRepository(db)
	formRepo := form.NewRepository(db)

	return &Dependencies{
		Response: response.NewRouter(response.NewHandler(response.NewService(responseRepo))),
		Form:     form.NewRouter(form.NewHandler(form.NewService(formRepo))),
	}
}
