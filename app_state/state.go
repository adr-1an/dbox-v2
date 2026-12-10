package app_state

import (
	"app/helpers/db"
	"database/sql"
	"io"
	"os"
)

type AppState struct {
	DB           *sql.DB
	DatabaseType string
	DSN          string
	MigrationDir string
	Out          io.Writer
}

func (state *AppState) Connect() error {
	if state.DB != nil {
		return nil
	}
	conn, err := db.Open(state.DatabaseType, state.DSN)
	if err != nil {
		return err
	}
	state.DB = conn
	return nil
}

func (state *AppState) Close() {
	if state.DB != nil {
		_ = state.DB.Close()
	}
}

func (state *AppState) MigrationIDs() ([]string, error) {
	entries, err := os.ReadDir(state.MigrationDir)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, entry := range entries {
		if entry.IsDir() {
			ids = append(ids, entry.Name())
		}
	}
	return ids, nil
}
