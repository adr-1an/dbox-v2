package migrate_condition

import (
	"app/app_state"
	"app/helpers/db"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func HandleMigrate(state *app_state.AppState, limit int, verbose bool) error {
	ids, err := state.MigrationIDs()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	applied, err := db.AppliedMigrations(state.DB)
	if err != nil {
		return fmt.Errorf("read migration history: %w", err)
	}

	appliedIDs := make(map[string]bool, len(applied))
	for _, migration := range applied {
		appliedIDs[migration.ID] = true
	}

	var pending []string
	for _, id := range ids {
		if !appliedIDs[id] {
			pending = append(pending, id)
		}
	}
	total := len(pending)
	if limit > 0 {
		total = min(limit, total)
	}
	if total == 0 {
		fmt.Fprintln(state.Out, "No migrations to run.")
		return nil
	}

	count := 0
	for _, id := range pending {
		if count == total {
			break
		}
		script, err := os.ReadFile(filepath.Join(state.MigrationDir, id, "up.sql"))
		if err != nil {
			return err
		}
		checksum := fmt.Sprintf("%x", sha256.Sum256(script))
		changed, err := db.RunMigration(state.DB, script,
			`INSERT INTO schema_migrations (id, checksum) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`,
			id, checksum)
		if err != nil {
			return fmt.Errorf("apply migration %s: %w", id, err)
		}
		if !changed {
			continue
		}
		count++
		fmt.Fprintf(state.Out, "[%d/%d] Applied %s\n", count, total, id)
		if verbose {
			fmt.Fprintf(state.Out, "      Checksum: %s\n", checksum)
		}
	}
	if count == 1 {
		fmt.Fprintln(state.Out, "Applied 1 migration.")
	} else {
		fmt.Fprintf(state.Out, "Applied %d migrations.\n", count)
	}
	return nil
}
