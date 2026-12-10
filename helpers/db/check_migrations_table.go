package db

import (
	"app/constants"
	"database/sql"
)

func CheckMigrationsTable(conn *sql.DB, dbType string) (bool, error) {
	query := `SELECT to_regclass('schema_migrations') IS NOT NULL`
	if dbType == constants.DBTypeSQLite {
		query = `SELECT EXISTS (SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = 'schema_migrations')`
	}
	var exists bool
	err := conn.QueryRow(query).Scan(&exists)
	return exists, err
}
