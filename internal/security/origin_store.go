package security

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Limits.
const (
	MaxArtifacts      = 1000 // of one request
	maxStoredBuilds   = 200_000
	maxOriginPatterns = 50
	maxUsedBy         = 20
	maxOriginItems    = 50_000
)

// Build is what a CI built, or what a person said is right (Accepted).
type Build struct {
	ID, Job, Number, Commit string
	BuiltAt, ReceivedAt     time.Time
	Accepted                bool
	Note, SentBy            string
	Artifacts               int
}

func (b *Build) label() string {
	s := b.Job + " #" + b.Number
	if b.Commit != "" {
		s += " (" + b.Commit[:min(len(b.Commit), 12)] + ")"
	}
	return s
}

// Artifact is one thing that a build produced.
type Artifact struct {
	// Path and SHA256 of a file, or Image and Digest of a container image.
	Path, SHA256, Image, Digest string
}

var commitID = regexp.MustCompile(`^[0-9a-f]{7,64}$`)

// row checks an artifact. A wrong one is refused with its place in the list: a pipeline that sends nonsense has to fail, not to be ignored.
func (x Artifact) row(i int) (kind, name, hash string, err error) {
	field := fmt.Sprintf("artifacts[%d]", i)
	sum, dig := strings.ToLower(strings.TrimSpace(x.SHA256)), strings.ToLower(strings.TrimSpace(x.Digest))
	switch {
	case (sum == "") == (dig == ""):
		return "", "", "", invalid(field, "needs either sha256 (of a file) or digest (of an image)")
	case sum != "":
		if !hexHash.MatchString(sum) {
			return "", "", "", invalid(field+".sha256", "must be 64 hexadecimal characters")
		}
		return OriginProgram, oneLine(x.Path, 1000), sum, nil
	}
	h, ok := strings.CutPrefix(dig, "sha256:")
	if !ok || !hexHash.MatchString(h) {
		return "", "", "", invalid(field+".digest", "must be sha256: and 64 hexadecimal characters")
	}
	return OriginImage, oneLine(x.Image, 1000), h, nil
}

// AddBuild stores what a CI built. Sending a build again adds what is new in it, so several jobs can report one build.
func (s *Store) AddBuild(ctx context.Context, orgID string, in Build, list []Artifact, a Actor) (*Build, error) {
	now := s.clock()
	in.Job, in.Number, in.Commit = oneLine(in.Job, 300), oneLine(in.Number, 100), strings.ToLower(strings.TrimSpace(in.Commit))
	switch {
	case in.Job == "":
		return nil, invalid("job", "is required")
	case in.Number == "":
		return nil, invalid("build", "is required")
	case in.Commit != "" && !commitID.MatchString(in.Commit):
		return nil, invalid("commit", "must be 7 to 64 hexadecimal characters")
	case len(list) == 0 || len(list) > MaxArtifacts:
		return nil, invalid("artifacts", "must be 1 to %d", MaxArtifacts)
	}
	if in.BuiltAt.IsZero() || in.BuiltAt.After(now) {
		in.BuiltAt = now
	}
	in.Accepted, in.Note = false, ""
	var kinds, names, hashes []string
	for i, x := range list {
		k, n, h, err := x.row(i)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(hashes, h) {
			kinds, names, hashes = append(kinds, k), append(names, n), append(hashes, h)
		}
	}
	return s.saveBuild(ctx, orgID, in, kinds, names, hashes, a, "security.build.add")
}

func (s *Store) saveBuild(ctx context.Context, orgID string, in Build, kinds, names, hashes []string, a Actor, action string) (*Build, error) {
	in.ReceivedAt = s.clock()
	in.SentBy = orDefault(a.APIKeyName, a.Email)
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var n int
		// The organization's row serializes the count with the insert.
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_builds WHERE org_id = (SELECT id FROM organizations WHERE id = $1 FOR UPDATE)`, orgID).Scan(&n); err != nil {
			return err
		}
		if n >= maxStoredBuilds {
			return invalid("build", "the organization already has %d builds; they are kept for 400 days", maxStoredBuilds)
		}
		// The time of the first report stays: it is what "the CI sent something" is measured by only for new ones.
		if err := tx.QueryRow(ctx, `INSERT INTO security_builds (org_id, job, build, commit_id, built_at, received_at, accepted, note, api_key_id, sent_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT (org_id, job, build, commit_id) DO UPDATE SET received_at = EXCLUDED.received_at
			RETURNING id::text, built_at`, orgID, in.Job, in.Number, in.Commit, in.BuiltAt, in.ReceivedAt, in.Accepted, in.Note, nullID(a.APIKeyID), Clean(in.SentBy, 300)).
			Scan(&in.ID, &in.BuiltAt); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO security_build_artifacts (build_id, org_id, sha256, kind, name)
			SELECT $1, $2, x.h, x.k, x.n FROM unnest($3::text[], $4::text[], $5::text[]) AS x(h, k, n) ON CONFLICT DO NOTHING`, in.ID, orgID, hashes, kinds, names); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_build_artifacts WHERE build_id = $1`, in.ID).Scan(&in.Artifacts); err != nil {
			return err
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, action, "security_build", in.ID, map[string]any{"job": in.Job, "build": in.Number, "commit": in.Commit, "artifacts": len(hashes), "note": in.Note})
		return tx.SendBatch(ctx, b).Close()
	})
	return &in, err
}

const buildColumns = `b.id::text, b.job, b.build, b.commit_id, b.built_at, b.received_at, b.accepted, b.note, b.sent_by`

func (b *Build) fields() []any {
	return []any{&b.ID, &b.Job, &b.Number, &b.Commit, &b.BuiltAt, &b.ReceivedAt, &b.Accepted, &b.Note, &b.SentBy}
}

// Builds lists the newest builds.
func (s *Store) Builds(ctx context.Context, orgID string, limit, offset int) ([]Build, int, error) {
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_builds WHERE org_id = $1`, orgID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+buildColumns+`, (SELECT count(*) FROM security_build_artifacts x WHERE x.build_id = b.id) FROM security_builds b
		WHERE b.org_id = $1 ORDER BY b.received_at DESC, b.id LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Build, error) {
		var b Build
		err := row.Scan(append(b.fields(), &b.Artifacts)...)
		return b, err
	})
	return out, total, err
}

// lastBuild is when the CI last sent something; nil = never.
func (s *Store) lastBuild(ctx context.Context, orgID string) (*time.Time, error) {
	var at *time.Time
	err := s.pool.QueryRow(ctx, `SELECT max(received_at) FROM security_builds WHERE org_id = $1 AND NOT accepted`, orgID).Scan(&at)
	return at, err
}

// ---- settings ----

// OriginSettings say what has to come from a CI.
type OriginSettings struct {
	State         string
	Paths         []string
	ImagePrefixes []string
}

// OriginSettings returns the settings.
func (s *Store) OriginSettings(ctx context.Context, orgID string) (*OriginSettings, error) {
	x := &OriginSettings{State: OriginOff, Paths: []string{}, ImagePrefixes: []string{}}
	err := s.pool.QueryRow(ctx, `SELECT state, paths, image_prefixes FROM security_origin_settings WHERE org_id = $1`, orgID).Scan(&x.State, &x.Paths, &x.ImagePrefixes)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return x, err
}

func (x *OriginSettings) normalize() error {
	if x.State != OriginOff && x.State != OriginPreview && x.State != OriginOn {
		return invalid("state", "must be off, preview or on")
	}
	clean := func(field string, in []string, ok func(string) string) ([]string, error) {
		out := []string{}
		for _, v := range in {
			if v = strings.TrimSpace(v); v == "" || slices.Contains(out, v) {
				continue
			}
			if len(v) > 500 || v != oneLine(v, 500) {
				return nil, invalid(field, "at most 500 characters on one line")
			}
			if msg := ok(v); msg != "" {
				return nil, invalid(field, "%q %s", v, msg)
			}
			out = append(out, v)
		}
		if len(out) > maxOriginPatterns {
			return nil, invalid(field, "at most %d", maxOriginPatterns)
		}
		return out, nil
	}
	var err error
	if x.Paths, err = clean("paths", x.Paths, func(v string) string {
		if _, err := path.Match(v, "/"); err != nil || !strings.HasPrefix(v, "/") || strings.Contains(strings.TrimSuffix(v, "/**"), "**") {
			return "must be an absolute path; * stands for one name, and /** at the end for everything below"
		}
		return ""
	}); err != nil {
		return err
	}
	if x.ImagePrefixes, err = clean("image_prefixes", x.ImagePrefixes, func(v string) string {
		if strings.ContainsAny(v, " *") || len(v) < 3 {
			return "must be the beginning of an image name, such as registry.example.com/shop/"
		}
		return ""
	}); err != nil {
		return err
	}
	if x.State != OriginOff && len(x.Paths)+len(x.ImagePrefixes) == 0 {
		return invalid("paths", "say which programs or images have to come from the CI first")
	}
	return nil
}

// UpdateOriginSettings replaces the settings. Findings can be switched on only after a CI has sent something: before, nothing could match.
func (s *Store) UpdateOriginSettings(ctx context.Context, orgID string, in OriginSettings, a Actor) (*OriginSettings, error) {
	if err := in.normalize(); err != nil {
		return nil, err
	}
	if in.State == OriginOn {
		last, err := s.lastBuild(ctx, orgID)
		if err != nil {
			return nil, err
		}
		if last == nil {
			return nil, invalid("state", "no build has arrived yet, so nothing could be recognized; add the step to your CI first and use the preview")
		}
	}
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO security_origin_settings (org_id, state, paths, image_prefixes, updated_by, updated_at) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (org_id) DO UPDATE SET state = EXCLUDED.state, paths = EXCLUDED.paths, image_prefixes = EXCLUDED.image_prefixes, updated_by = EXCLUDED.updated_by,
		updated_at = EXCLUDED.updated_at`, orgID, in.State, in.Paths, in.ImagePrefixes, nullID(a.UserID), s.clock())
	audit(b, orgID, a, "security.origin.settings.update", "security_origin", "", map[string]any{"state": in.State, "paths": in.Paths, "image_prefixes": in.ImagePrefixes})
	if err := s.inTx(ctx, func(tx pgx.Tx) error { return tx.SendBatch(ctx, b).Close() }); err != nil {
		return nil, err
	}
	return &in, nil
}

// AcceptOrigin says that what runs now and is in no build is right, and why: for the day on which the CI starts to report, when everything
// that runs was built before. Each is accepted as it is; another version is reported like any other. Only in the preview: later, a finding
// is accepted with an exception, which has an owner and an end.
func (s *Store) AcceptOrigin(ctx context.Context, orgID, reason string, a Actor) (int, error) {
	if reason = oneLine(reason, 500); reason == "" {
		return 0, invalid("reason", "is required")
	}
	set, err := s.OriginSettings(ctx, orgID)
	if err != nil {
		return 0, err
	}
	if set.State != OriginPreview {
		return 0, invalid("state", "what runs can be accepted only in the preview")
	}
	items, err := s.originItems(ctx, orgID)
	if err != nil {
		return 0, err
	}
	var kinds, names, hashes []string
	for i := range items {
		it := &items[i]
		if it.GoneAt == nil && it.Hash != "" && slices.Contains([]string{VerdictUnknown, VerdictChanged, VerdictWaiting}, it.Verdict) && !slices.Contains(hashes, it.Hash) {
			kinds, names, hashes = append(kinds, it.Kind), append(names, Clean(it.Name, 1000)), append(hashes, it.Hash)
		}
	}
	if len(hashes) == 0 {
		return 0, nil
	}
	now := s.clock()
	_, err = s.saveBuild(ctx, orgID, Build{Job: "accepted", Number: now.Format("2006-01-02T15:04:05.000Z"), BuiltAt: now, Accepted: true, Note: reason}, kinds, names, hashes,
		a, "security.origin.accept")
	return len(hashes), err
}

// ---- what runs ----

// saveOrigin replaces what is known to run on a host by a newer complete report. What no longer runs is kept for a while, because the next version is
// judged by what ran before it.
func (s *Store) saveOrigin(ctx context.Context, orgID, kind, host, hostName string, at time.Time, items []OriginItem, truncated bool) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO security_origin_hosts AS x (org_id, host_id, kind, host_name, reported_at, truncated) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (org_id, host_id, kind) DO UPDATE SET host_name = EXCLUDED.host_name, reported_at = EXCLUDED.reported_at, truncated = EXCLUDED.truncated
			WHERE x.reported_at < EXCLUDED.reported_at`, orgID, host, kind, Clean(hostName, 300), at, truncated)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT x.name, x.verdict, coalesce(x.build_id::text, ''), coalesce(x.before_build::text, ''), coalesce(b.accepted, false)
			FROM security_origin_items x LEFT JOIN security_builds b ON b.id = x.build_id
			WHERE x.org_id = $1 AND x.host_id = $2 AND x.kind = $3 ORDER BY coalesce(x.gone_at, 'infinity'), x.since`, orgID, host, kind)
		if err != nil {
			return err
		}
		before := map[string]string{} // name -> the build of what ran last
		if _, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (struct{}, error) {
			var (
				name, verdict, build, prev string
				accepted                   bool
			)
			err := row.Scan(&name, &verdict, &build, &prev, &accepted)
			if verdict == VerdictMatch {
				if prev = build; accepted {
					prev = "" // what was put there by hand is replaced by hand
				}
			}
			if prev != "" {
				before[name] = prev
			}
			return struct{}{}, err
		}); err != nil {
			return err
		}
		b := &pgx.Batch{}
		var names, hashes []string
		for _, it := range items {
			if it.Name == "" || len(it.Name) > 1024 || len(it.Reference) > 1024 {
				continue
			}
			used := []string{}
			for _, u := range it.UsedBy[:min(len(it.UsedBy), maxUsedBy)] {
				used = append(used, oneLine(u, 300))
			}
			if it.Hashes == nil {
				it.Hashes = []string{}
			}
			names, hashes = append(names, it.Name), append(hashes, it.Hash)
			b.Queue(`INSERT INTO security_origin_items AS x (org_id, host_id, kind, name, hash, hashes, reference, used_by, size, skipped, since, before_build)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) ON CONFLICT (org_id, host_id, kind, name, hash) DO UPDATE SET hashes = EXCLUDED.hashes,
				reference = EXCLUDED.reference, used_by = EXCLUDED.used_by, size = EXCLUDED.size, skipped = EXCLUDED.skipped, gone_at = NULL`,
				orgID, host, kind, it.Name, it.Hash, it.Hashes, it.Reference, used, it.Size, it.Skipped, at, nullID(before[it.Name]))
		}
		if !truncated { // otherwise one that is missing may run as well
			b.Queue(`UPDATE security_origin_items x SET gone_at = $4 WHERE org_id = $1 AND host_id = $2 AND kind = $3 AND gone_at IS NULL
				AND NOT EXISTS (SELECT 1 FROM unnest($5::text[], $6::text[]) AS n(name, hash) WHERE n.name = x.name AND n.hash = x.hash)`, orgID, host, kind, at, names, hashes)
		}
		b.Queue(`DELETE FROM security_origin_items WHERE org_id = $1 AND host_id = $2 AND kind = $3 AND gone_at < $4`, orgID, host, kind, at.Add(-30*24*time.Hour))
		return tx.SendBatch(ctx, b).Close()
	})
}

const originSelect = `SELECT x.host_id, coalesce(nullif(h.host_name, ''), a.host_name, ''), x.kind, x.name, x.hash, x.hashes, x.reference, x.used_by, x.size, x.skipped, x.since,
		x.gone_at, x.verdict, h.reported_at, coalesce(x.build_id::text, ''), coalesce(x.before_build::text, ''),
		b.job, b.build, b.commit_id, b.built_at, b.received_at, b.accepted, b.note, b.sent_by,
		p.job, p.build, p.commit_id, p.built_at, p.received_at, p.accepted, p.note, p.sent_by
	FROM security_origin_items x JOIN security_origin_hosts h ON h.org_id = x.org_id AND h.host_id = x.host_id AND h.kind = x.kind
	LEFT JOIN agent_hosts a ON a.org_id = x.org_id AND a.host_id = x.host_id
	LEFT JOIN security_builds b ON b.id = x.build_id LEFT JOIN security_builds p ON p.id = x.before_build`

func scanOrigin(row pgx.CollectableRow) (OriginItem, error) {
	type nullable struct {
		job, number, commit, note, by *string
		built, received               *time.Time
		accepted                      *bool
	}
	var (
		it   OriginItem
		b, p nullable
	)
	to := func(n *nullable) []any {
		return []any{&n.job, &n.number, &n.commit, &n.built, &n.received, &n.accepted, &n.note, &n.by}
	}
	dst := []any{&it.HostID, &it.HostName, &it.Kind, &it.Name, &it.Hash, &it.Hashes, &it.Reference, &it.UsedBy, &it.Size, &it.Skipped, &it.Since, &it.GoneAt, &it.Verdict,
		&it.ReportedAt, &it.buildID, &it.beforeID}
	if err := row.Scan(append(append(dst, to(&b)...), to(&p)...)...); err != nil {
		return it, err
	}
	build := func(id string, n *nullable) *Build {
		if n.job == nil {
			return nil
		}
		return &Build{ID: id, Job: *n.job, Number: *n.number, Commit: *n.commit, BuiltAt: *n.built, ReceivedAt: *n.received, Accepted: *n.accepted, Note: *n.note, SentBy: *n.by}
	}
	it.Build, it.Before = build(it.buildID, &b), build(it.beforeID, &p)
	return it, nil
}

func (s *Store) originItems(ctx context.Context, orgID string) ([]OriginItem, error) {
	rows, err := s.pool.Query(ctx, originSelect+` WHERE x.org_id = $1 ORDER BY x.host_id, x.kind, x.name, x.hash LIMIT $2`, orgID, maxOriginItems)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanOrigin)
}

// buildsOf returns the newest build of every hash that one produced.
func (s *Store) buildsOf(ctx context.Context, orgID string, items []OriginItem) (map[string]string, error) {
	var hashes []string
	for i := range items {
		hashes = append(hashes, items[i].Hashes...)
	}
	out := map[string]string{}
	if len(hashes) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT ON (x.sha256) x.sha256, x.build_id::text FROM security_build_artifacts x JOIN security_builds b ON b.id = x.build_id
		WHERE x.org_id = $1 AND x.sha256 = ANY($2) ORDER BY x.sha256, b.accepted, b.built_at DESC, b.id`, orgID, hashes)
	if err != nil {
		return nil, err
	}
	var hash, build string
	_, err = pgx.ForEachRow(rows, []any{&hash, &build}, func() error { out[hash] = build; return nil })
	return out, err
}

func (s *Store) saveVerdicts(ctx context.Context, orgID string, items []*OriginItem) error {
	for part := range slices.Chunk(items, 1000) {
		b := &pgx.Batch{}
		for _, it := range part {
			b.Queue(`UPDATE security_origin_items SET verdict = $6, build_id = $7 WHERE org_id = $1 AND host_id = $2 AND kind = $3 AND name = $4 AND hash = $5`,
				orgID, it.HostID, it.Kind, it.Name, it.Hash, it.Verdict, nullID(it.buildID))
		}
		if err := s.pool.SendBatch(ctx, b).Close(); err != nil {
			return err
		}
	}
	return nil
}

// ---- what people see ----

// OriginOverview is how the comparison stands.
type OriginOverview struct {
	Settings OriginSettings
	// Verdicts counts what runs by verdict.
	Verdicts map[string]int
	// Hosts report what runs; Silent of them have not for a while, and what is known of them is old.
	Hosts, Silent int
	Builds        int
	LastBuildAt   *time.Time
	// BuildsSilent: the CI has sent nothing for so long that findings no longer close.
	BuildsSilent bool
}

// OriginOverview returns it.
func (s *Store) OriginOverview(ctx context.Context, orgID string) (*OriginOverview, error) {
	set, err := s.OriginSettings(ctx, orgID)
	if err != nil {
		return nil, err
	}
	now := s.clock()
	o := &OriginOverview{Settings: *set, Verdicts: map[string]int{}}
	if err := s.pool.QueryRow(ctx, `SELECT count(DISTINCT host_id), count(DISTINCT host_id) FILTER (WHERE reported_at < $2) FROM security_origin_hosts
		WHERE org_id = $1 AND (kind = 'program' OR $3)`, orgID, now.Add(-originFresh), len(set.ImagePrefixes) > 0).Scan(&o.Hosts, &o.Silent); err != nil {
		return nil, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_builds WHERE org_id = $1 AND NOT accepted`, orgID).Scan(&o.Builds); err != nil {
		return nil, err
	}
	if o.LastBuildAt, err = s.lastBuild(ctx, orgID); err != nil {
		return nil, err
	}
	o.BuildsSilent = o.LastBuildAt != nil && now.Sub(*o.LastBuildAt) > buildsSilent
	rows, err := s.pool.Query(ctx, `SELECT verdict, count(*) FROM security_origin_items WHERE org_id = $1 AND gone_at IS NULL AND verdict <> '' GROUP BY verdict`, orgID)
	if err != nil {
		return nil, err
	}
	var (
		verdict string
		n       int
	)
	_, err = pgx.ForEachRow(rows, []any{&verdict, &n}, func() error { o.Verdicts[verdict] = n; return nil })
	return o, err
}

// OriginFilter selects what runs.
type OriginFilter struct {
	HostID, Search string
	Verdicts       []string
	Limit, Offset  int
}

// OriginItems lists what runs, what is wrong first.
func (s *Store) OriginItems(ctx context.Context, orgID string, f OriginFilter) ([]OriginItem, int, error) {
	where := ` WHERE x.org_id = $1 AND x.gone_at IS NULL AND ($2 = '' OR x.host_id = $2) AND (cardinality($3::text[]) = 0 OR x.verdict = ANY($3))
		AND ($4 = '' OR strpos(lower(x.reference || ' ' || array_to_string(x.used_by, ' ')), lower($4)) > 0)`
	if f.Verdicts == nil {
		f.Verdicts = []string{}
	}
	args := []any{orgID, f.HostID, f.Verdicts, f.Search}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_origin_items x`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, originSelect+where+` ORDER BY array_position(ARRAY['changed', 'unknown', 'waiting', 'unchecked', 'match', 'outside', ''], x.verdict),
		2, x.host_id, x.kind, x.name, x.hash LIMIT $5 OFFSET $6`, append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, scanOrigin)
	return out, total, err
}
