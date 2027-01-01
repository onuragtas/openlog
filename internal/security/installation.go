package security

import (
	"context"
	"errors"

	"github.com/onuragtas/openlog/internal/store/postgres"
)

// CategoryInstallation is what openlog finds out about its own installation (D-188). Built-in rules only.
const CategoryInstallation = "installation"

// States of CategoryInstallation.
const (
	InstallationRestoreFailed   = "restore_failed"
	InstallationRestoreUntested = "restore_untested"
	InstallationBackupExposed   = "backup_exposed"
)

// SubjectInstallation is openlog itself.
const SubjectInstallation = "installation"

const (
	installationScope = "installation"
	// installationKey is the system_state document that names the organization the findings belong to.
	installationKey = "installation_findings"
)

type installationOwner struct {
	OrgID string `json:"org_id"`
}

// SyncInstallation makes the open findings about the installation equal to states (state → what the evidence says). They belong to the
// organization that is told about problems of openlog; when that becomes another one, those of the former one are resolved.
func (s *Store) SyncInstallation(ctx context.Context, orgID string, states map[string]string) error {
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT org_id::text FROM security_findings WHERE scope = $1 AND source = $2 AND status <> 'resolved' AND org_id <> $3::uuid`,
		installationScope, SourceRules, orgID)
	if err != nil {
		return err
	}
	var former []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		former = append(former, id)
	}
	rows.Close()
	errs := []error{rows.Err()}
	for _, id := range former {
		_, err := s.syncStates(ctx, id, installationScope, nil)
		errs = append(errs, err)
	}

	rules, err := s.sensorRules(ctx, orgID)
	if err != nil {
		return err
	}
	var obs []Observation
	for state, text := range states {
		e := Event{At: s.clock(), Category: CategoryInstallation, Fields: map[string]string{"State": state}}
		for _, r := range rules {
			if r.Category != CategoryInstallation {
				continue
			}
			if got, ok := r.Match(&e); ok {
				o := sensorObservation(r, &e, got, text)
				o.Kind, o.Scope, o.HostVerified = KindState, installationScope, nil
				o.Subject = Subject{Type: SubjectInstallation, ID: "openlog", Name: "openlog"}
				obs = append(obs, o)
			}
		}
	}
	_, err = s.syncStates(ctx, orgID, installationScope, obs)
	return errors.Join(append(errs, err, postgres.PutSystemState(ctx, s.pool, installationKey, installationOwner{OrgID: orgID}))...)
}
