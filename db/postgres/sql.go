package postgres

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func Migrations() fs.FS {
	fsys, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic(fmt.Errorf("invalid migrations path: %w", err))
	}
	return fsys
}
