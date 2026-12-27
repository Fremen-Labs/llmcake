package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"llmcake/internal/jsonx"
)

const (
	MilestoneReleaseCake   = "release_cake"
	MilestoneBugSquashTart = "bug_squash_tart"
	milestoneDailyCap      = 6
)

var (
	ErrInvalidMilestone   = errors.New("invalid milestone")
	ErrDuplicateMilestone = errors.New("duplicate milestone")
	ErrMilestoneDailyCap  = errors.New("milestone daily cap reached")
)

// MilestoneRequest describes a verified engineering milestone claim.
type MilestoneRequest struct {
	Kind      string `json:"kind"` // "release_cake" | "bug_squash_tart"
	Repo      string `json:"repo"`
	CommitSHA string `json:"commit_sha"`
	PRRef     string `json:"pr_ref,omitempty"`
	Branch    string `json:"branch,omitempty"`
	TestSuite string `json:"test_suite,omitempty"`
	BotID     string `json:"bot_id,omitempty"`
	BotName   string `json:"bot_name,omitempty"`
}

// MilestoneRecord persists provenance for an earned dev-work cake.
type MilestoneRecord struct {
	ID        string `json:"id"`
	Key       string `json:"key"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Repo      string `json:"repo"`
	CommitSHA string `json:"commit_sha"`
	PRRef     string `json:"pr_ref,omitempty"`
	Branch    string `json:"branch,omitempty"`
	TestSuite string `json:"test_suite,omitempty"`
	BotID     string `json:"bot_id,omitempty"`
	BotName   string `json:"bot_name,omitempty"`
	CakeName  string `json:"cake_name"`
	AtUnixMs  int64  `json:"at_unix_ms"`
}

type milestoneDoc struct {
	V       int               `json:"v"`
	Claimed map[string]bool   `json:"claimed"`
	Day     string            `json:"day,omitempty"`
	Today   int               `json:"today,omitempty"`
	Records []MilestoneRecord `json:"records"`
}

var milestoneMu sync.Mutex

func loadMilestoneDoc(home string) (milestoneDoc, error) {
	doc := milestoneDoc{V: 1, Claimed: map[string]bool{}}
	if home == "" {
		return doc, nil
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return doc, nil
		}
		return doc, err
	}
	defer func() { _ = root.Close() }()
	raw, err := root.ReadFile("milestones.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return doc, nil
		}
		return doc, err
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return milestoneDoc{V: 1, Claimed: map[string]bool{}}, nil
	}
	if doc.Claimed == nil {
		doc.Claimed = map[string]bool{}
	}
	return doc, nil
}

func saveMilestoneDoc(home string, doc milestoneDoc) error {
	if home == "" {
		return nil
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return err
	}
	raw, err := jsonx.Encode(doc)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	return root.WriteFile("milestones.json", raw, 0o600)
}

// HasMilestoneKind reports whether the install has earned at least one milestone of kind.
func HasMilestoneKind(home, kind string) bool {
	milestoneMu.Lock()
	defer milestoneMu.Unlock()
	doc, err := loadMilestoneDoc(home)
	if err != nil {
		return false
	}
	for _, r := range doc.Records {
		if r.Kind == kind {
			return true
		}
	}
	return false
}

// ListMilestones returns all persisted dev-work cake provenance records (newest first).
func (e *Engine) ListMilestones() ([]MilestoneRecord, error) {
	milestoneMu.Lock()
	defer milestoneMu.Unlock()
	doc, err := loadMilestoneDoc(e.home)
	if err != nil {
		return nil, err
	}
	out := make([]MilestoneRecord, len(doc.Records))
	for i := range doc.Records {
		out[len(doc.Records)-1-i] = doc.Records[i]
	}
	return out, nil
}

// AwardMilestone verifies deduplication + daily cap, persists provenance, and awards a real cake slice.
func (e *Engine) AwardMilestone(ctx context.Context, req MilestoneRequest) (MilestoneRecord, Result, error) {
	if err := ctx.Err(); err != nil {
		return MilestoneRecord{}, Result{}, err
	}
	kind := strings.ToLower(strings.TrimSpace(req.Kind))
	repo := strings.TrimSpace(req.Repo)
	sha := strings.TrimSpace(req.CommitSHA)
	pr := strings.TrimSpace(req.PRRef)
	if kind != MilestoneReleaseCake && kind != MilestoneBugSquashTart {
		return MilestoneRecord{}, Result{}, fmt.Errorf("%w: kind must be release_cake or bug_squash_tart", ErrInvalidMilestone)
	}
	if repo == "" || (sha == "" && pr == "") {
		return MilestoneRecord{}, Result{}, fmt.Errorf("%w: repo and commit_sha (or pr_ref) are required", ErrInvalidMilestone)
	}
	ident := sha
	if ident == "" {
		ident = pr
	}
	dedupeKey := strings.ToLower(kind + "|" + repo + "|" + ident)

	milestoneMu.Lock()
	defer milestoneMu.Unlock()
	doc, err := loadMilestoneDoc(e.home)
	if err != nil {
		return MilestoneRecord{}, Result{}, err
	}
	if doc.Claimed[dedupeKey] {
		return MilestoneRecord{}, Result{}, ErrDuplicateMilestone
	}
	now := e.now()
	day := now.UTC().Format("2006-01-02")
	if doc.Day != day {
		doc.Day = day
		doc.Today = 0
	}
	if doc.Today >= milestoneDailyCap {
		return MilestoneRecord{}, Result{}, ErrMilestoneDailyCap
	}

	title := "Release Cake"
	if kind == MilestoneBugSquashTart {
		title = "Bug-Squash Tart"
	}
	note := fmt.Sprintf("milestone %s: %s@%s", kind, repo, ident)
	cakeRes, err := e.appendAwardBot(ctx, note, req.BotID, req.BotName)
	if err != nil {
		return MilestoneRecord{}, Result{}, err
	}

	rec := MilestoneRecord{
		ID:        cakeRes.ID,
		Key:       dedupeKey,
		Kind:      kind,
		Title:     title,
		Repo:      repo,
		CommitSHA: sha,
		PRRef:     pr,
		Branch:    strings.TrimSpace(req.Branch),
		TestSuite: strings.TrimSpace(req.TestSuite),
		BotID:     strings.TrimSpace(req.BotID),
		BotName:   strings.TrimSpace(req.BotName),
		CakeName:  cakeRes.CakeName,
		AtUnixMs:  now.UnixMilli(),
	}
	doc.Claimed[dedupeKey] = true
	doc.Today++
	doc.Records = append(doc.Records, rec)
	if err := saveMilestoneDoc(e.home, doc); err != nil {
		return MilestoneRecord{}, Result{}, err
	}
	return rec, cakeRes, nil
}
