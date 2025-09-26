package form

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	dbform "github.com/cholazzzb/tform-be/internal/db/generated/form"
)

func (r *FormRepository) CreateForm(ctx context.Context, userID string, params CreateFormCommand) error {
	UserID, err := uuid.Parse(userID)
	if err != nil {
		r.logger.Error(err.Error())
		return err
	}

	_, err = r.Pg.CreateForm(ctx, dbform.CreateFormParams{
		UserID: UserID,
		Title:  params.Title,
		Description: sql.NullString{
			String: params.Description,
			Valid:  params.Description != "",
		},
	})

	if err != nil {
		r.logger.Error(err.Error())
	}

	return err
}
