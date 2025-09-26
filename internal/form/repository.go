package form

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/cholazzzb/tform-be/internal/db"

	dbform "github.com/cholazzzb/tform-be/internal/db/generated/form"
	custom_logger "github.com/cholazzzb/tform-be/pkg/logger"
)

type FormRepo interface {
	FormCommandRepo
	FormQueryRepo
}

type FormCommandRepo interface {
	CreateForm(ctx context.Context, userID string, params CreateFormCommand) error
}
type FormQueryRepo interface {
	GetListForm(
		ctx context.Context,
		userID string,
		limit int,
		cursor FormCursor,
	) ([]dbform.Form, error)
}

type FormRepository struct {
	db     *sql.DB
	Pg     *dbform.Queries
	logger *slog.Logger
}

func NewRepository(sqlRepo *db.SqlRepository) *FormRepository {
	sublogger := custom_logger.Get().With(slog.String("domain", "form"), slog.String("layer", "repo"))
	queries := dbform.New(sqlRepo.Db)

	return &FormRepository{
		db:     sqlRepo.Db,
		Pg:     queries,
		logger: sublogger,
	}
}
