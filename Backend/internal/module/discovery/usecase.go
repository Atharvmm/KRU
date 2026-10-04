package discovery

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/Atharvmm/KRU/internal/config"
	"github.com/Atharvmm/KRU/internal/module/profile"
	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/cache"
	"github.com/Atharvmm/KRU/pkg/database/mysql"
)

// HackathonMembership is satisfied by the hackathon usecase.
type HackathonMembership interface {
	IsParticipant(ctx context.Context, hackathonID, userID uint64) (bool, error)
	IsRegistrationOpen(ctx context.Context, hackathonID uint64) (bool, error)
}

// ProjectOwnership is satisfied by the project usecase.
type ProjectOwnership interface {
	OwnerOf(ctx context.Context, id uint64) (uint64, error)
}

type Usecase struct {
	repo     *Repository
	cache    *cache.Cache
	profiles *profile.Usecase
	hacks    HackathonMembership
	projects ProjectOwnership
	cfg      config.DiscoveryConfig
}

func NewUsecase(repo *Repository, c *cache.Cache, profiles *profile.Usecase, hacks HackathonMembership, projects ProjectOwnership, cfg config.DiscoveryConfig) *Usecase {
	return &Usecase{repo: repo, cache: c, profiles: profiles, hacks: hacks, projects: projects, cfg: cfg}
}

// Deck returns the next page of cards for the viewer.
func (u *Usecase) Deck(ctx context.Context, viewerID uint64, req DeckRequest) (*DeckResponse, error) {
	if err := u.validate(ctx, viewerID, &req); err != nil {
		return nil, err
	}
	if req.Limit <= 0 || req.Limit > 50 {
		req.Limit = u.cfg.PageSize
	}
	ctxType, ctxID := contextOf(req)
	key := u.deckKey(viewerID, req)

	var pool []ScoredCandidate
	fromCache := false
	if !req.Refresh {
		if err := u.cache.GetJSON(ctx, key, &pool); err == nil {
			fromCache = true
		} else if !errors.Is(err, cache.ErrMiss) {
			// Redis hiccup: fall through to recompute rather than fail the request.
			fromCache = false
		}
	}
	if !fromCache {
		var err error
		pool, err = u.buildPool(ctx, viewerID, req)
		if err != nil {
			return nil, err
		}
		_ = u.cache.SetJSON(ctx, key, pool, u.cfg.DeckCacheTTL)
	}

	// Drop anything swiped since the pool was cached (cheap indexed lookup).
	swiped, err := u.repo.SwipedTargets(ctx, viewerID, req.Mode, ctxType, ctxID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	live := make([]ScoredCandidate, 0, len(pool))
	for _, sc := range pool {
		if _, done := swiped[sc.UserID]; !done {
			live = append(live, sc)
		}
	}

	page := live
	if len(page) > req.Limit {
		page = page[:req.Limit]
	}
	ids := make([]uint64, 0, len(page))
	for _, sc := range page {
		ids = append(ids, sc.UserID)
	}
	cards, err := u.profiles.Cards(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]DeckCard, 0, len(page))
	for _, sc := range page {
		card, ok := cards[sc.UserID]
		if !ok {
			continue
		}
		out = append(out, DeckCard{Card: card, CompatibilityScore: sc.Score, ScoreBreakdown: sc.Breakdown})
	}
	return &DeckResponse{
		Mode: req.Mode, HackathonID: req.HackathonID, ProjectID: req.ProjectID,
		Cards: out, Remaining: max(0, len(live)-len(out)), FromCache: fromCache,
	}, nil
}

// ScorePair scores two specific users (used when a match is created).
func (u *Usecase) ScorePair(ctx context.Context, viewerID, otherID uint64, mode Mode, hackathonID, projectID uint64) (float64, ScoreBreakdown, error) {
	me, err := u.repo.Self(ctx, viewerID)
	if err != nil {
		return 0, ScoreBreakdown{}, err
	}
	other, err := u.repo.Self(ctx, otherID)
	if err != nil {
		return 0, ScoreBreakdown{}, err
	}
	sc := scoreContext{mode: mode, hackathonID: hackathonID, now: time.Now()}
	if projectID > 0 {
		sc.rolesNeeded, _ = u.repo.ProjectRolesNeeded(ctx, projectID)
	}
	s, b := score(me, other, sc)
	return s, b, nil
}

// Invalidate drops all cached decks for a user (called on profile update / swipe bursts).
func (u *Usecase) Invalidate(ctx context.Context, userID uint64) error {
	return u.cache.DelPattern(ctx, fmt.Sprintf("deck:%d:*", userID))
}

// ---------------------------------------------------------------- internals

func (u *Usecase) validate(ctx context.Context, viewerID uint64, req *DeckRequest) error {
	switch req.Mode {
	case ModeProject, ModeHackathon:
	default:
		return apperror.Validation("mode must be 'project' or 'hackathon'")
	}
	if req.Mode == ModeHackathon {
		if req.HackathonID == 0 {
			return apperror.Validation("hackathon_id is required in hackathon mode")
		}
		open, err := u.hacks.IsRegistrationOpen(ctx, req.HackathonID)
		if err != nil {
			return err
		}
		if !open {
			return apperror.Conflict("registration for this hackathon has closed")
		}
		ok, err := u.hacks.IsParticipant(ctx, req.HackathonID, viewerID)
		if err != nil {
			return apperror.Internal(err)
		}
		if !ok {
			return apperror.Forbidden("join the hackathon before browsing its participants")
		}
		req.ProjectID = 0
	}
	if req.Mode == ModeProject && req.ProjectID > 0 {
		owner, err := u.projects.OwnerOf(ctx, req.ProjectID)
		if err != nil {
			return err
		}
		if owner != viewerID {
			return apperror.Forbidden("you can only recruit for your own project")
		}
		// Recruiting for my project -> show people who want a project.
		if req.Filters.ProjectIntent == "" {
			req.Filters.ProjectIntent = "want_project"
		}
	}
	return nil
}

func (u *Usecase) buildPool(ctx context.Context, viewerID uint64, req DeckRequest) ([]ScoredCandidate, error) {
	me, err := u.repo.Self(ctx, viewerID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.NotFound("complete your profile first")
		}
		return nil, apperror.Internal(err)
	}

	// Project-mode default: people with the complementary intent. Someone who
	// *wants* a project should see people who *have* one and vice-versa.
	if req.Mode == ModeProject && req.Filters.ProjectIntent == "" && req.ProjectID == 0 {
		switch me.ProjectIntent {
		case "want_project":
			req.Filters.ProjectIntent = "have_project"
		case "have_project":
			req.Filters.ProjectIntent = "want_project"
		}
	}

	cands, err := u.repo.HardFilter(ctx, viewerID, req, u.cfg.CandidateLimit)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	sc := scoreContext{mode: req.Mode, hackathonID: req.HackathonID, now: time.Now()}
	if req.ProjectID > 0 {
		sc.rolesNeeded, _ = u.repo.ProjectRolesNeeded(ctx, req.ProjectID)
	}

	scored := make([]ScoredCandidate, 0, len(cands))
	roleSets := make(map[uint64]map[uint64]struct{}, len(cands))
	for _, c := range cands {
		s, b := score(me, c, sc)
		if c.IsPro {
			s = min(100, s+3) // "Respect premium features": small boost for pro users
		}
		scored = append(scored, ScoredCandidate{UserID: c.UserID, Score: s, Breakdown: b})
		roleSets[c.UserID] = c.Roles
	}
	sort.SliceStable(scored, func(i, j int) bool { return scored[i].Score > scored[j].Score })
	return diversify(scored, roleSets), nil
}

// diversify is a light Stage-5 pass: avoid showing many identical role sets in a
// row by greedily demoting a candidate whose roles equal the previous pick's.
func diversify(sorted []ScoredCandidate, roles map[uint64]map[uint64]struct{}) []ScoredCandidate {
	if len(sorted) < 3 {
		return sorted
	}
	out := make([]ScoredCandidate, 0, len(sorted))
	remaining := append([]ScoredCandidate(nil), sorted...)
	var last map[uint64]struct{}
	for len(remaining) > 0 {
		pick := 0
		if last != nil {
			for i := 0; i < len(remaining) && i < 5; i++ { // only look a few ahead to stay cheap
				if !sameSet(roles[remaining[i].UserID], last) {
					pick = i
					break
				}
			}
		}
		out = append(out, remaining[pick])
		last = roles[remaining[pick].UserID]
		remaining = append(remaining[:pick], remaining[pick+1:]...)
	}
	return out
}

func sameSet(a, b map[uint64]struct{}) bool {
	if len(a) != len(b) || len(a) == 0 {
		return false
	}
	for k := range a {
		if _, ok := b[k]; !ok {
			return false
		}
	}
	return true
}

func (u *Usecase) deckKey(viewerID uint64, req DeckRequest) string {
	raw, _ := json.Marshal(req.Filters)
	sum := sha1.Sum(raw)
	return fmt.Sprintf("deck:%d:%s:%d:%d:%s", viewerID, req.Mode, req.HackathonID, req.ProjectID, hex.EncodeToString(sum[:8]))
}
