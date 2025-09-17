package migrator

import (
	"database/sql"
	"fmt"

	migrate "github.com/rubenv/sql-migrate"

	"github.com/cholazzzb/tform-be/internal/config"

	custom_logger "github.com/cholazzzb/tform-be/pkg/logger"
)

func newMigrator() *migrate.FileMigrationSource {
	var dir string
	switch config.ENV.DB_TYPE {
	case "postgres":
		dir = "./migration/postgresql"
	case "mysql":
		dir = "./migration/mysql"
	default:
		custom_logger.Get().Error("config.ENV.DB_TYPE is not recognized")
		panic("config.ENV.DB_TYPE is not recognized")
	}

	return &migrate.FileMigrationSource{
		Dir: dir,
	}
}

func MigrateUp(dbSql *sql.DB) {
	n, err := migrate.Exec(dbSql, config.ENV.DB_TYPE, newMigrator(), migrate.Up)
	if err != nil {
		custom_logger.Get().Error("failed to migrate database", "error", err)
		panic("failed to migrate database")
	}
	fmt.Printf("Applied %d migrations!\n", n)
}
