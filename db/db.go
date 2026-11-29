// Package db owns the app-wide SQL Server connection pool.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	_ "github.com/microsoft/go-mssqldb" // registers the "sqlserver" driver
)

// Main is the app-wide connection pool, set by Connect.
var Main *sql.DB

// Row is what *sql.Row and *sql.Rows have in common, so one scan function can
// read a row from either.
type Row interface {
	Scan(dest ...any) error
}

// Connect opens the pool, checks the database is reachable and sets Main.
// databaseURL looks like sqlserver://user:pass@localhost:1433?database=pt.
// Call it once in main before anything uses Main.
func Connect(ctx context.Context, databaseURL string) error {
	p, err := sql.Open("sqlserver", databaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	p.SetMaxOpenConns(10)
	p.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := p.PingContext(pingCtx); err != nil {
		p.Close()
		return fmt.Errorf("ping database: %w", err)
	}

	Main = p
	return nil
}

// IDsJSON encodes ids as a JSON array, e.g. "[1,2,3]", for OPENJSON. SQL
// Server has no array parameters, so a list of IDs is sent this way and read
// back with
//
//	WHERE id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))
//
// OPENJSON's [key] is the 0-based index, for queries that need the order.
// nil gives "[]".
func IDsJSON(ids []int64) string {
	b := make([]byte, 0, 2+len(ids)*8)
	b = append(b, '[')
	for i, id := range ids {
		if i > 0 {
			b = append(b, ',')
		}
		b = strconv.AppendInt(b, id, 10)
	}
	b = append(b, ']')
	return string(b)
}
