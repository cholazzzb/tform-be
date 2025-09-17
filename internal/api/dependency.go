package api

import (
	"github.com/cholazzzb/tform-be/internal/db"
	"github.com/cholazzzb/tform-be/internal/response"
)

type Dependencies struct {
	Response *response.Router
}

func NewDependencies(db *db.SqlRepository) *Dependencies {

	responseRepo := response.NewRepository(db)

	return &Dependencies{
		Response: response.NewRouter(response.NewHandler(response.NewService(responseRepo))),
	}
}
