package backup

import (
	"context"
	"encoding/json"
	"errors"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/store/postgres"
)

// StateFile is the copy of the state next to the backups. It is the one that counts: the database may be the thing that was lost, or
// restored to a time before the last backup.
const StateFile = "backup-status.json"

// Files implements Store with a file and, for the console, system_state.
type Files struct {
	Path string
	Pool *pgxpool.Pool // nil: the file only
}

// Load implements Store.
func (f Files) Load(context.Context) (State, bool, error) {
	var s State
	b, err := os.ReadFile(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return s, false, nil
	}
	if err != nil {
		return s, false, err
	}
	return s, true, json.Unmarshal(b, &s)
}

// Save implements Store.
func (f Files) Save(ctx context.Context, s State) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := f.Path + ".tmp"
	if err = os.WriteFile(tmp, b, 0o640); err == nil {
		err = os.Rename(tmp, f.Path)
	}
	if f.Pool == nil {
		return err
	}
	return errors.Join(err, postgres.PutSystemState(ctx, f.Pool, StateKey, s))
}
