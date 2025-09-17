package main

import (
	"github.com/cholazzzb/tform-be/internal/config"

	fiberapp "github.com/cholazzzb/tform-be/internal/fiber-app"

	"github.com/cholazzzb/tform-be/pkg/logger"
)

func main() {
	config.GetEnv(".env")

	dbSql := fiberapp.NewSQL(fiberapp.WithMigration())
	app := fiberapp.GetApp(dbSql)

	logger.Get().Error(app.Listen(":8080").Error())
}
