package security

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

// A machine without an agent cannot say that it has begun to listen on another port; the next discovery can (docs/contracts/discovery.md §5, D-187).

// saveMachinePorts compares the open ports of each machine with those of the discovery before. Like a new machine, a new port is only reported when the
// organization asked for it: on a network with laptops and phones an address belongs to another device every day.
func (s *Store) saveMachinePorts(ctx context.Context, orgID string, j *ScanJob, found []ProbedMachine) error {
	d, err := s.Discovery(ctx, orgID)
	if err != nil {
		return err
	}
	rules, err := s.sensorRules(ctx, orgID)
	if err != nil {
		return err
	}
	rules = slices.DeleteFunc(rules, func(r *Rule) bool { return r.Category != CategoryScanChange || !d.AlertNew })
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var changes []factChange
		for _, m := range found {
			f := ScanFacts{Kind: FactMachinePort, Group: m.Address, Complete: true}
			for _, p := range m.Ports {
				f.Facts = append(f.Facts, ScanFact{Key: strconv.Itoa(p), Name: strconv.Itoa(p)})
			}
			list, err := s.saveFacts(ctx, tx, orgID, j, &f, now)
			if err != nil {
				return err
			}
			changes = append(changes, list...)
		}
		// A machine that is silent for long is another one when its address answers again.
		if _, err := tx.Exec(ctx, `DELETE FROM security_scan_fact_sets WHERE org_id = $1 AND scan = $2 AND scope = $3 AND seen_at < $4`, orgID, j.Scan, j.Scope, now.Add(-60*24*time.Hour)); err != nil {
			return err
		}
		groups, err := groupObservations(changeObservations(rules, j, changes, nil, now), now)
		if err != nil || len(groups) == 0 {
			return err
		}
		_, err = s.observeTx(ctx, tx, orgID, groups, "")
		return err
	})
}
