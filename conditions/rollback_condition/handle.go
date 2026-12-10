package rollback_condition

import (
	"app/app_state"
	"app/helpers/db"
	"fmt"
	"os"
	"path/filepath"
)

func HandleRollback(state *app_state.AppState, limit int, verbose bool) error {
	applied, err := db.AppliedMigrations(state.DB)
	if err != nil {
		return fmt.Errorf("read migration history: %w", err)
	}
	if len(applied) == 0 {
		fmt.Fprintln(state.Out, "No migrations to roll back.")
		return nil
	}

	total := min(limit, len(applied))
	count := 0
	for _, migration := range applied {
		if count == total {
			break
		}
		id := migration.ID
		if !filepath.IsLocal(id) || filepath.Base(id) != id {
			return fmt.Errorf("invalid migration ID %q", id)
		}
		script, err := os.ReadFile(filepath.Join(state.MigrationDir, id, "down.sql"))
		if err != nil {
			return err
		}

		changed, err := db.RunMigration(state.DB, script,
			`DELETE FROM schema_migrations WHERE id = $1 AND checksum = $2`, id, migration.Checksum)
		if err != nil {
			return fmt.Errorf("roll back migration %s: %w", id, err)
		}
		if !changed {
			continue
		}
		count++
		fmt.Fprintf(state.Out, "[%d/%d] Rolled back %s\n", count, total, id)
		if verbose {
			fmt.Fprintf(state.Out, "      Checksum: %s\n", migration.Checksum)
		}
	}
	if count == 1 {
		fmt.Fprintln(state.Out, "Rolled back 1 migration.")
	} else {
		fmt.Fprintf(state.Out, "Rolled back %d migrations.\n", count)
	}
	return nil
}
