package response

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/cholazzzb/tform-be/internal/db"

	dbresponse "github.com/cholazzzb/tform-be/internal/db/generated/response"
	custom_logger "github.com/cholazzzb/tform-be/pkg/logger"
)

type ResponseRepo interface {
	ResponseCommandRepo
	ResponseQueryRepo
}
type ResponseCommandRepo interface {
	CreateResponse(
		ctx context.Context,
	) error
	CreateAnswer(
		ctx context.Context,
		params CreateAnswerCommand,
	) error
}
type ResponseQueryRepo interface{}

type ResponseRepository struct {
	db     *sql.DB
	Pg     *dbresponse.Queries
	logger *slog.Logger
}

func NewRepository(sqlRepo *db.SqlRepository) *ResponseRepository {
	sublogger := custom_logger.Get().With(slog.String("domain", "response"), slog.String("layer", "repo"))
	queries := dbresponse.New(sqlRepo.Db)

	return &ResponseRepository{
		db:     sqlRepo.Db,
		Pg:     queries,
		logger: sublogger,
	}
}
