package backup

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Snapshot is the state of the database a dump is made from.
type Snapshot struct {
	// ID is for pg_dump --snapshot; "" = pg_dump takes its own, and nothing is known about the rows.
	ID string
	// Tables are the rows of each table in the snapshot.
	Tables map[string]int64
	// DatabaseBytes is the size of the database on the disk.
	DatabaseBytes int64
}

// Snapshots opens a snapshot that lives as long as fn runs.
type Snapshots interface {
	With(ctx context.Context, fn func(Snapshot) error) error
}

// PGSnapshots counts with the same snapshot the dump is made from, so that a restored copy has to have exactly these numbers.
type PGSnapshots struct {
	Pool *pgxpool.Pool
	// Database is the one that is dumped. When the pool is connected to another one, nothing is counted.
	Database string
}

const countTimeout = 30 * time.Minute

// TablesSQL lists the tables a dump holds; the restore test asks the same of the copy.
const TablesSQL = `SELECT n.nspname || '.' || c.relname, format('%I.%I', n.nspname, c.relname) FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
	WHERE c.relkind = 'r' AND c.relpersistence <> 't' AND n.nspname <> 'information_schema' AND n.nspname NOT LIKE 'pg\_%' ORDER BY 1`

// With implements Snapshots. When the rows cannot be counted, the dump is made without them.
func (p PGSnapshots) With(ctx context.Context, fn func(Snapshot) error) error {
	tx, err := p.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return fn(Snapshot{})
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	s, err := p.read(ctx, tx)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		_ = tx.Rollback(ctx)
		return fn(Snapshot{})
	}
	return fn(s)
}

func (p PGSnapshots) read(ctx context.Context, tx pgx.Tx) (Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, countTimeout)
	defer cancel()
	s := Snapshot{Tables: map[string]int64{}}
	if _, err := tx.Exec(ctx, "SET LOCAL statement_timeout = 0; SET LOCAL idle_in_transaction_session_timeout = 0; SET LOCAL max_parallel_workers_per_gather = 0"); err != nil {
		return s, err
	}
	var db string
	if err := tx.QueryRow(ctx, "SELECT current_database(), pg_database_size(current_database()), pg_export_snapshot()").Scan(&db, &s.DatabaseBytes, &s.ID); err != nil {
		return s, err
	}
	if db != p.Database {
		return s, fmt.Errorf("connected to %q, and %q is dumped", db, p.Database)
	}
	type table struct{ Name, Quoted string }
	rows, err := tx.Query(ctx, TablesSQL)
	if err != nil {
		return s, err
	}
	tables, err := pgx.CollectRows(rows, pgx.RowToStructByPos[table])
	if err != nil {
		return s, err
	}
	for _, t := range tables {
		var n int64
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM ONLY "+t.Quoted).Scan(&n); err != nil {
			return s, err
		}
		s.Tables[t.Name] = n
	}
	return s, nil
}
