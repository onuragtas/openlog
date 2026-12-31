package inventory

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// BlockInserter inserts rows into <table>_local on the shard of keyColumns (clickhouse.ShardedWriter).
type BlockInserter interface {
	Insert(ctx context.Context, table string, keyColumns, columns []string, token string, rows [][]any) error
}

var (
	shardKey      = []string{"tenant_id", "host_id"}
	changeColumns = []string{"tenant_id", "host_id", "time", "previous_time", "category", "item_key", "kind",
		"old_data", "new_data", "explained_by", "related", "recorded_at"}
	logColumns = []string{"tenant_id", "host_id", "snapshot_time", "snapshot_id", "item_count", "state", "logged_at"}
)

const insertBatch = 10000

func insertAll(ctx context.Context, ins BlockInserter, table string, columns []string, rows [][]any) error {
	token := "inventory:" + uuid.NewString()
	for i := 0; i < len(rows); i += insertBatch {
		end := min(i+insertBatch, len(rows))
		if err := ins.Insert(ctx, table, shardKey, columns, token+":"+strconv.Itoa(i), rows[i:end]); err != nil {
			return err
		}
	}
	return nil
}

func changeRows(changes []Change) ([][]any, error) {
	out := make([][]any, len(changes))
	for i, c := range changes {
		related := ""
		if len(c.Related) > 0 {
			b, err := json.Marshal(c.Related)
			if err != nil {
				return nil, err
			}
			related = string(b)
		}
		out[i] = []any{c.TenantID, c.HostID, c.Time.UTC(), c.PreviousTime.UTC(), c.Category, c.Key, c.Kind,
			c.Old, c.New, c.ExplainedBy, related, c.RecordedAt.UTC()}
	}
	return out, nil
}

// mark is a snapshot whose state is decided.
type mark struct {
	tenantID, hostID string
	snapshot
	state uint8
}

func markRows(marks []mark, now time.Time) [][]any {
	out := make([][]any, len(marks))
	for i, m := range marks {
		out[i] = []any{m.tenantID, m.hostID, m.time.UTC(), m.id, m.items, m.state, now.UTC()}
	}
	return out
}
