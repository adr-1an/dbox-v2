package db

import (
	"app/constants"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

func Open(dbType, dsn string) (*sql.DB, error) {
	switch dbType {
	case "":
		return nil, fmt.Errorf("set DB_TYPE to postgres or sqlite")
	case constants.DBTypePostgres, constants.DBTypeSQLite:
	default:
		return nil, fmt.Errorf("unsupported DB_TYPE %q", dbType)
	}
	if dsn == "" {
		return nil, fmt.Errorf("set DB_DSN to the database connection string")
	}
	conn, err := sql.Open(dbType, dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s connection: %w", dbType, err)
	}
	if dbType == constants.DBTypeSQLite {
		// In-memory SQLite databases belong to a single connection.
		conn.SetMaxOpenConns(1)
	}
	return conn, nil
}
