package db

import "database/sql"

type Migration struct {
	ID       string
	Checksum string
}

func AppliedMigrations(conn *sql.DB) ([]Migration, error) {
	rows, err := conn.Query(`SELECT id, checksum FROM schema_migrations ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var migrations []Migration
	for rows.Next() {
		var m Migration
		if err := rows.Scan(&m.ID, &m.Checksum); err != nil {
			return nil, err
		}
		migrations = append(migrations, m)
	}
	return migrations, rows.Err()
}

// RunMigration claims the history change first so concurrent commands cannot
// execute the same script twice. The script and history commit together.
func RunMigration(conn *sql.DB, script []byte, historyQuery string, args ...any) (bool, error) {
	tx, err := conn.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(historyQuery, args...)
	if err != nil {
		return false, err
	}
	changed, err := result.RowsAffected()
	if err != nil || changed == 0 {
		return false, err
	}
	if _, err := tx.Exec(string(script)); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}
