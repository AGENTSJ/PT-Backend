package db

import (
	"context"
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"
)

// migrations is db/migrations compiled into the binary, so the Docker image
// can migrate without the .sql files on disk.
//
//go:embed migrations/*.sql
var migrations embed.FS

// Migrate runs a goose command against Main using the embedded migrations.
// args is the command and its arguments, e.g. ["status"], ["down"] or
// ["up-to", "3"]. No args means "up".
func Migrate(ctx context.Context, args []string) error {
	command := "up"
	if len(args) > 0 {
		command = args[0]
		args = args[1:]
	}

	goose.SetBaseFS(migrations)
	if err := goose.SetDialect("sqlserver"); err != nil {
		return err
	}
	if err := goose.RunContext(ctx, command, Main, "migrations", args...); err != nil {
		return fmt.Errorf("migrate %s: %w", command, err)
	}
	return nil
}
