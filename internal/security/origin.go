package security

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Where running programs come from (docs/contracts/program-origin.md, D-176): a CI says what it built, the hosts say what runs, and what should
// have come from the CI and did not is a finding. This file judges; origin_store.go keeps both sides.

const (
	originEvery = time.Minute
	imagesEvery = 5 * time.Minute
	// originFresh is how old the last report of a host may be: the sensor and the inventory both send one every hour.
	originFresh = 3 * time.Hour
	// originGrace: many pipelines deploy first and say what they built afterwards.
	originGrace = 15 * time.Minute
	// originGone is how long what stopped running still counts: stopping a service does not show that its program was right.
	originGone = 7 * 24 * time.Hour
	// originKeep is how long the list of a host that no longer reports is kept. Its findings stay.
	originKeep = 30 * 24 * time.Hour
	// buildsSilent is how long a CI may send nothing before nothing is concluded from a build that is missing.
	buildsSilent = 30 * 24 * time.Hour
	buildKeep    = 400 * 24 * time.Hour
)

// CategoryOrigin are programs and images that should have come from a CI. Built-in rules only.
const CategoryOrigin = "program_origin"

// Kinds of what runs.
const (
	OriginProgram = "program"
	OriginImage   = "image"
)

// States of the comparison.
const (
	OriginOff     = "off"
	OriginPreview = "preview"
	OriginOn      = "on"
)

// Verdicts.
const (
	VerdictOutside   = "outside"   // no pattern covers it
	VerdictUnchecked = "unchecked" // it has no hash
	VerdictWaiting   = "waiting"   // no build has it, and it is new: the build may still be reported
	VerdictMatch     = "match"
	VerdictUnknown   = "unknown" // no build has it
	VerdictChanged   = "changed" // no build has it, and a build had what ran here before
)

// OriginItem is a program or image that runs on a host.
type OriginItem struct {
	HostID, HostName string
	Kind, Name, Hash string
	Hashes           []string
	Reference        string
	UsedBy           []string
	Size             int64
	Skipped          string
	Since            time.Time
	GoneAt           *time.Time
	Verdict          string
	// Build is the one it is from, and Before the one that what ran here before was from.
	Build, Before *Build
	// ReportedAt is when the host last said what runs on it.
	ReportedAt time.Time

	buildID, beforeID string
}

// covers reports whether a path matches a pattern: * is anything within one directory name, and ** at the end anything below.
func covers(pattern, name string) bool {
	if dir, ok := strings.CutSuffix(pattern, "/**"); ok {
		parts := strings.Split(name, "/")
		n := strings.Count(dir, "/") + 1
		return len(parts) > n && covers(dir, strings.Join(parts[:n], "/"))
	}
	ok, err := path.Match(pattern, name)
	return ok && err == nil
}

// inScope reports whether the organization wants this to come from its CI.
func (x *OriginSettings) inScope(it *OriginItem) bool {
	if it.Kind == OriginProgram {
		return slices.ContainsFunc(x.Paths, func(p string) bool { return covers(p, it.Name) })
	}
	return slices.ContainsFunc(x.ImagePrefixes, func(p string) bool { return strings.HasPrefix(it.Reference, p) })
}

// judgeOrigin says what is to be said about an item. builds has the build of every hash that one produced.
func judgeOrigin(x *OriginSettings, it *OriginItem, builds map[string]string, now time.Time) (verdict, build string) {
	if !x.inScope(it) {
		return VerdictOutside, ""
	}
	for _, h := range it.Hashes {
		if b := builds[h]; b != "" {
			return VerdictMatch, b
		}
	}
	switch {
	case len(it.Hashes) == 0 || it.Skipped != "":
		return VerdictUnchecked, ""
	case now.Sub(it.Since) < originGrace:
		return VerdictWaiting, ""
	case it.beforeID != "":
		return VerdictChanged, ""
	}
	return VerdictUnknown, ""
}

// counts reports whether an item still says something: it runs, or stopped a short while ago and nothing that a build produced took its place.
func (it *OriginItem) counts(matched map[string]bool, now time.Time) bool {
	return it.GoneAt == nil || now.Sub(*it.GoneAt) < originGone && !matched[it.HostID+"\x00"+it.Name]
}

func (it *OriginItem) text() string {
	what := "the program"
	if it.Kind == OriginImage {
		what = "the image " + it.Reference
	}
	text := fmt.Sprintf("%s run by %s is in no build: %s", what, strings.Join(it.UsedBy, ", "), it.Hash)
	if b := it.Before; b != nil {
		text += fmt.Sprintf("; what ran before it was built by %s", b.label())
	}
	return text
}

// programOrigin judges what runs, once a minute. Silence closes nothing: neither that of a host nor that of the CI.
func (s *sensorRun) programOrigin(ctx context.Context) error {
	e, st, org := s.e, s.e.store, s.st.OrgID
	e.mu.Lock()
	due, images := s.now.Sub(e.originAt[org]) >= originEvery, s.now.Sub(e.imagesAt[org]) >= imagesEvery
	e.mu.Unlock()
	if !due {
		return nil
	}
	set, err := st.OriginSettings(ctx, org)
	if err != nil {
		return err
	}
	if set.State != OriginOff {
		var failed error                 // the containers are read from ClickHouse; the programs can be judged without it
		if images && e.o.Images != nil { // without prefixes too: what was covered before is then no longer
			if failed = s.readImages(ctx, set); failed == nil {
				e.mu.Lock()
				e.imagesAt[org] = s.now
				e.mu.Unlock()
			}
		}
		if err := errors.Join(failed, s.judge(ctx, set)); err != nil {
			return fmt.Errorf("origin of programs: %w", err)
		}
	}
	e.mu.Lock()
	e.originAt[org] = s.now
	e.mu.Unlock()
	return nil
}

func (s *sensorRun) judge(ctx context.Context, set *OriginSettings) error {
	st, org := s.e.store, s.st.OrgID
	items, err := st.originItems(ctx, org)
	if err != nil {
		return err
	}
	builds, err := st.buildsOf(ctx, org, items)
	if err != nil {
		return err
	}
	fresh, matched := map[string]bool{}, map[string]bool{}
	var changed []*OriginItem
	for i := range items {
		it := &items[i]
		if s.now.Sub(it.ReportedAt) > originFresh {
			continue // what was concluded stays as it is
		}
		fresh[it.Kind+"\x00"+it.HostID] = true
		verdict, build := judgeOrigin(set, it, builds, s.now)
		if verdict != it.Verdict || build != it.buildID {
			it.Verdict, it.buildID = verdict, build
			changed = append(changed, it)
		}
		if verdict == VerdictMatch && it.GoneAt == nil {
			matched[it.HostID+"\x00"+it.Name] = true
		}
	}
	if err := st.saveVerdicts(ctx, org, changed); err != nil {
		return err
	}
	if set.State != OriginOn {
		return s.buildsStopped(ctx, false, nil)
	}
	last, err := st.lastBuild(ctx, org)
	if err != nil {
		return err
	}
	silent := last == nil || s.now.Sub(*last) > buildsSilent
	if err := s.buildsStopped(ctx, silent, last); err != nil {
		return err
	}
	for _, kind := range []string{OriginProgram, OriginImage} {
		var obs []Observation
		for i := range items {
			it := &items[i]
			if it.Kind != kind || !fresh[kind+"\x00"+it.HostID] || !it.counts(matched, s.now) || it.Verdict != VerdictUnknown && it.Verdict != VerdictChanged {
				continue
			}
			ev := Event{At: s.now, HostID: it.HostID, HostName: it.HostName, Category: CategoryOrigin,
				Fields: map[string]string{"State": it.Verdict, "Kind": kind, "Program": it.Name}}
			if kind == OriginProgram { // the sensor signs what it sends; the inventory need not be signed
				ev.Verified = ptr(true)
			}
			for _, o := range s.match(&ev, it.text()) {
				o.Kind, o.Scope = KindState, "program-origin:"+kind
				if it.Verdict == VerdictChanged {
					o.Urgent, o.Change = true, true // the deployments near it are named next to it
				}
				obs = append(obs, o)
			}
		}
		res, err := st.syncStatesKeeping(ctx, org, SourceRules, "program-origin:"+kind, obs, func(host string) bool { return silent || !fresh[kind+"\x00"+host] })
		if err != nil {
			return err
		}
		s.e.cFindings.WithLabelValues("opened").Add(float64(res.Opened))
		s.e.cFindings.WithLabelValues("reopened").Add(float64(res.Reopened))
	}
	return nil
}

// originSilent is the state of a CI that reports nothing any more.
const originSilent = "builds_stopped"

// buildsStopped keeps the finding about a silent CI. It is about the whole organization, and only while programs have to come from the CI.
func (s *sensorRun) buildsStopped(ctx context.Context, silent bool, last *time.Time) error {
	var obs []Observation
	if silent {
		text := "no build has been reported yet"
		if last != nil {
			text = "the last build was reported on " + last.UTC().Format(time.DateOnly)
		}
		ev := Event{At: s.now, Category: CategoryOrigin, Fields: map[string]string{"State": originSilent}}
		for _, o := range s.match(&ev, text) {
			o.Kind, o.Scope, o.HostVerified, o.Subject = KindState, originSilent, nil, Subject{Type: SubjectCI, ID: "ci", Name: "CI"}
			obs = append(obs, o)
		}
	}
	_, err := s.e.store.syncStates(ctx, s.st.OrgID, originSilent, obs)
	return err
}

// SubjectCI is what builds the organization's programs.
const SubjectCI = "ci"

// programs stores what a sensor reported.
func (s *sensorRun) programs(ctx context.Context, r *SensorRow) error {
	var rep sensorevent.Programs
	if json.Unmarshal([]byte(r.Detail), &rep) != nil {
		return nil
	}
	var items []OriginItem
	for _, p := range rep.Programs[:min(len(rep.Programs), sensorevent.MaxPrograms)] {
		it := OriginItem{Kind: OriginProgram, Name: p.Path, Reference: p.Path, UsedBy: p.Units, Size: p.Size, Skipped: Clean(p.Skipped, 40)}
		if hexHash.MatchString(p.SHA256) {
			it.Hash, it.Hashes = p.SHA256, []string{p.SHA256}
		}
		items = append(items, it)
	}
	return s.e.store.saveOrigin(ctx, s.st.OrgID, OriginProgram, r.HostID, r.HostName, r.At, items, rep.Truncated)
}

var hexHash = regexp.MustCompile(`^[0-9a-f]{64}$`)

// ---- images ----

// HostImages are the running containers of a host, from its newest inventory.
type HostImages struct {
	HostID     string
	At         time.Time
	Containers []RunningContainer
}

// RunningContainer is a container with what its image is known by.
type RunningContainer struct {
	Name         string   `json:"name"`
	Image        string   `json:"image"`
	ImageID      string   `json:"image_id"`
	ImageDigests []string `json:"image_digests"`
	State        string   `json:"state"`
}

// ImageReader reads which images run.
type ImageReader interface {
	// RunningImages returns every host with an inventory. prefixes limits the containers, not the hosts.
	RunningImages(ctx context.Context, tenantID string, prefixes []string) ([]HostImages, error)
}

// ClickHouseImages reads the inventory through the tenant-scoped query layer.
type ClickHouseImages struct{ DB *query.DB }

const maxImageRows = 50_000

// RunningImages implements ImageReader.
func (c ClickHouseImages) RunningImages(ctx context.Context, tenantID string, prefixes []string) ([]HostImages, error) {
	sc, err := c.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := sc.Query(ctx, sc.From(query.InventorySnapshots).Columns("host_id", "toUnixTimestamp64Milli(max(snapshot_time)) AS at").GroupBy("host_id").OrderBy("host_id").
		Limit(maxImageRows))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HostImages
	at := map[string]int{}
	for rows.Next() {
		var (
			h  HostImages
			ms int64
		)
		if err := rows.Scan(&h.HostID, &ms); err != nil {
			return nil, err
		}
		h.At = time.UnixMilli(ms).UTC()
		at[h.HostID] = len(out)
		out = append(out, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	latest := sc.From(query.InventorySnapshots).Columns("host_id", "argMax(snapshot_id, snapshot_time)").GroupBy("host_id")
	items, err := sc.Query(ctx, sc.From(query.InventoryItems).Columns("host_id", "item_key", "any(data) AS d").Where("category = {category:String}").Param("category", "container").
		WhereIn("(host_id, snapshot_id)", latest).
		Where("JSONExtractString(data, 'state') = 'running' AND arrayExists(p -> startsWith(JSONExtractString(data, 'image'), p), {prefixes:Array(String)})").
		Param("prefixes", prefixes).GroupBy("host_id", "item_key").OrderBy("host_id", "item_key").Limit(maxImageRows))
	if err != nil {
		return nil, err
	}
	defer items.Close()
	for items.Next() {
		var (
			host, key, raw string
			x              RunningContainer
		)
		if err := items.Scan(&host, &key, &raw); err != nil {
			return nil, err
		}
		if i, ok := at[host]; ok && json.Unmarshal([]byte(raw), &x) == nil {
			out[i].Containers = append(out[i].Containers, x)
		}
	}
	return out, items.Err()
}

// SkippedNoDigest: the host's agent does not report the digests of images.
const SkippedNoDigest = "no_digest"

var (
	digest  = regexp.MustCompile(`sha256:([0-9a-f]{64})$`)
	tagPart = regexp.MustCompile(`:[^/:]+$`)
)

// imageName is a reference without digest and tag: what stays the same from one version to the next.
func imageName(ref string) string {
	ref, _, _ = strings.Cut(ref, "@")
	return tagPart.ReplaceAllString(ref, "")
}

func imageItems(list []RunningContainer) []OriginItem {
	var out []OriginItem
	at := map[string]int{}
	for _, c := range list {
		it := OriginItem{Kind: OriginImage, Name: imageName(c.Image), Reference: c.Image, UsedBy: []string{c.Name}}
		// The id first: it does not change when the same image is pulled from a second registry.
		for _, v := range append([]string{c.ImageID}, append(slices.Clone(c.ImageDigests), c.Image)...) {
			if m := digest.FindStringSubmatch(v); m != nil && !slices.Contains(it.Hashes, m[1]) {
				it.Hashes = append(it.Hashes, m[1])
			}
		}
		if len(it.Hashes) > 0 {
			it.Hash = it.Hashes[0]
		}
		if c.ImageDigests == nil && !strings.Contains(c.Image, "@") {
			// An infra agent from before 0.1.164 knows the id only, and a build usually knows the digest: that they differ says nothing.
			it.Skipped = SkippedNoDigest
		}
		key := it.Name + "\x00" + it.Hash
		if i, ok := at[key]; ok {
			out[i].UsedBy = append(out[i].UsedBy, c.Name)
			continue
		}
		at[key] = len(out)
		out = append(out, it)
	}
	return out
}

func (s *sensorRun) readImages(ctx context.Context, set *OriginSettings) error {
	hosts, err := s.e.o.Images.RunningImages(ctx, s.st.TenantID, set.ImagePrefixes)
	if err != nil {
		return err
	}
	for _, h := range hosts {
		if err := s.e.store.saveOrigin(ctx, s.st.OrgID, OriginImage, h.HostID, "", h.At, imageItems(h.Containers), false); err != nil {
			return err
		}
	}
	return nil
}
