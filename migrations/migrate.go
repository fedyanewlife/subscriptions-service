package migrations

import (
	"context"
	"embed"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

//go:embed *.sql
var fs embed.FS

func RunMigrations(ctx context.Context, conn *pgx.Conn) error {
	files, err := fs.ReadDir(".")
	if err != nil {
		return fmt.Errorf("read migration files: %w", err)
	}

	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".up.sql") {
			continue
		}

		content, err := fs.ReadFile(file.Name())
		if err != nil {
			return fmt.Errorf("read file %s: %w", file.Name(), err)
		}

		fmt.Printf("Applying migration: %s\n", file.Name())
		if _, err := conn.Exec(ctx, string(content)); err != nil {
			return fmt.Errorf("execute mitgration %s: %w", file.Name(), err)
		}
	}

	return nil
}
