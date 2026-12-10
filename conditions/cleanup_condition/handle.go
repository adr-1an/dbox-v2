package cleanup_condition

import (
	"app/app_state"
	"app/helpers/db"
	"fmt"
)

func HandleCleanup(state *app_state.AppState, verbose bool) error {
	dirs, err := state.MigrationIDs()
	if err != nil {
		return err
	}
	applied, err := db.AppliedMigrations(state.DB)
	if err != nil {
		return fmt.Errorf("read migration history: %w", err)
	}

	present := make(map[string]bool, len(dirs))
	for _, id := range dirs {
		present[id] = true
	}

	var missing []db.Migration
	for _, migration := range applied {
		if !present[migration.ID] {
			missing = append(missing, migration)
		}
	}
	if len(missing) == 0 {
		fmt.Fprintln(state.Out, "No stray migration records found.")
		return nil
	}

	tx, err := state.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var deleted []string
	for _, migration := range missing {
		result, err := tx.Exec(`DELETE FROM schema_migrations WHERE id = $1 AND checksum = $2`,
			migration.ID, migration.Checksum)
		if err != nil {
			return fmt.Errorf("delete history for %s: %w", migration.ID, err)
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count > 0 {
			deleted = append(deleted, migration.ID)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	if verbose {
		for _, id := range deleted {
			fmt.Fprintln(state.Out, "Deleted history for", id)
		}
	}
	if len(deleted) == 1 {
		fmt.Fprintln(state.Out, "Deleted 1 stray migration record.")
	} else {
		fmt.Fprintf(state.Out, "Deleted %d stray migration records.\n", len(deleted))
	}
	return nil
}
