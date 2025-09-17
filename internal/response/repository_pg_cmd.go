package response

import (
	"context"

	"github.com/google/uuid"
)

func (r *ResponseRepository) CreateResponse(
	ctx context.Context,
) error {
	_, err := r.Pg.CreateResponse(ctx, uuid.NullUUID{
		Valid: true,
		UUID:  uuid.New(),
	})
	return err
}

func (r *ResponseRepository) CreateAnswer(
	ctx context.Context,
	params CreateAnswerCommand,
) error {
	return nil
}
