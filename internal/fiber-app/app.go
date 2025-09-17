package fiberapp

import (
	"database/sql"
	"sync"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"github.com/cholazzzb/tform-be/internal/api"
	"github.com/cholazzzb/tform-be/internal/config"

	"github.com/cholazzzb/tform-be/internal/db"
	custom_logger "github.com/cholazzzb/tform-be/pkg/logger"
	"github.com/cholazzzb/tform-be/pkg/migrator"

	_ "github.com/lib/pq"
)

var lock = &sync.Mutex{}

var app *fiber.App

func GetApp(dbSql *sql.DB) *fiber.App {
	if app == nil {
		lock.Lock()
		defer lock.Unlock()

		if app == nil {

			app = fiber.New()

			app.Use(logger.New(logger.Config{
				TimeFormat: "2006-01-02T15:04:05-0700",
			}))

			app.Use(cors.New())

			sqlRepo := db.NewSqlRepository(dbSql)

			api.SetupRoutes(app, api.NewDependencies(sqlRepo))
		}
	}

	return app
}

func NewSQL(options ...func(*sql.DB)) *sql.DB {
	dbSql, err := sql.Open(config.ENV.DB_TYPE, config.ENV.DB_CON_STRING)
	if err != nil {
		custom_logger.Get().Error(err.Error())
		panic("failed to connect sql database")
	}

	for _, opt := range options {
		opt(dbSql)
	}

	return dbSql
}

func WithMigration() func(*sql.DB) {
	return func(dbSql *sql.DB) {
		migrator.MigrateUp(dbSql)
	}
}
