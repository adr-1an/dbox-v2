package status_condition

import (
	"app/app_state"
	"app/helpers/db"
	"errors"
	"fmt"
	"os"
)

func HandleStatus(state *app_state.AppState) error {
	ids, err := state.MigrationIDs()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	applied, err := db.AppliedMigrations(state.DB)
	if err != nil {
		return fmt.Errorf("read migration history: %w", err)
	}

	unmatched := make(map[string]bool, len(applied))
	for _, migration := range applied {
		unmatched[migration.ID] = true
	}

	appliedCount := 0
	for _, id := range ids {
		if unmatched[id] {
			fmt.Fprintf(state.Out, "Applied  %s\n", id)
			appliedCount++
			delete(unmatched, id)
		} else {
			fmt.Fprintf(state.Out, "Pending  %s\n", id)
		}
	}
	for _, migration := range applied {
		if unmatched[migration.ID] {
			fmt.Fprintf(state.Out, "Missing  %s\n", migration.ID)
		}
	}

	fmt.Fprintf(state.Out, "%d migration(s) found, %d applied, %d not applied.\n",
		len(ids), appliedCount, len(ids)-appliedCount)
	if len(unmatched) > 0 {
		fmt.Fprintf(state.Out, "%d applied migration(s) missing from disk.\n", len(unmatched))
	}
	return nil
}
