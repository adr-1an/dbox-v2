package init_condition

import (
	"app/app_state"
	"fmt"
)

func HandleInit(state *app_state.AppState, verbose bool) error {
	if verbose {
		fmt.Fprintf(state.Out, "Creating the migrations table for %s...\n", state.DatabaseType)
	}
	_, err := state.DB.Exec(`
CREATE TABLE IF NOT EXISTS schema_migrations (
    id TEXT NOT NULL PRIMARY KEY,
    checksum TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
)`)
	if err != nil {
		return fmt.Errorf("create migrations table: %w", err)
	}
	fmt.Fprintln(state.Out, "Database initialized.")
	return nil
}
