package form

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	dbform "github.com/cholazzzb/tform-be/internal/db/generated/form"
)

func (r *FormRepository) GetListForm(
	ctx context.Context,
	userID string,
	limit int,
	cursor FormCursor,
) ([]dbform.Form, error) {
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return []dbform.Form{}, err
	}
	id, err := uuid.Parse(cursor.ID)
	if err != nil {
		return []dbform.Form{}, err
	}

	params := dbform.GetListFormByCursorParams{
		UserID:    userUUID,
		CreatedAt: sql.NullTime{Time: cursor.CreatedAt, Valid: true},
		ID:        id,
		Limit:     int32(limit),
	}

	list, err := r.Pg.GetListFormByCursor(ctx, params)
	if err != nil {
		return []dbform.Form{}, err
	}

	return list, nil
}
