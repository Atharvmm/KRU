package match

import (
	"context"
	"fmt"
	"time"

	"github.com/Atharvmm/KRU/internal/config"
	"github.com/Atharvmm/KRU/internal/module/discovery"
	"github.com/Atharvmm/KRU/internal/module/profile"
	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/cache"
	"github.com/Atharvmm/KRU/pkg/database/mysql"
	"github.com/Atharvmm/KRU/pkg/eventbus"
	"github.com/Atharvmm/KRU/pkg/moderation"
)

type Usecase struct {
	repo     *Repository
	cache    *cache.Cache
	profiles *profile.Usecase
	scorer   *discovery.Usecase
	bus      eventbus.Bus
	quota    config.QuotaConfig
}

func NewUsecase(repo *Repository, c *cache.Cache, profiles *profile.Usecase, scorer *discovery.Usecase, bus eventbus.Bus, quota config.QuotaConfig) *Usecase {
	return &Usecase{repo: repo, cache: c, profiles: profiles, scorer: scorer, bus: bus, quota: quota}
}

// ---------------------------------------------------------------- swipe

func (u *Usecase) Swipe(ctx context.Context, userID uint64, req SwipeRequest) (*SwipeResult, error) {
	if err := moderation.Check(req.Note); err != nil {
		return nil, err
	}
	if req.TargetID == userID {
		return nil, apperror.Validation("you cannot swipe on yourself")
	}
	exists, flagged, _, err := u.repo.UserState(ctx, req.TargetID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if !exists || flagged {
		return nil, apperror.NotFound("user not available")
	}
	if blocked, err := u.repo.IsBlockedEitherWay(ctx, userID, req.TargetID); err != nil {
		return nil, apperror.Internal(err)
	} else if blocked {
		return nil, apperror.Forbidden("cannot interact with this user")
	}
	_, _, isPro, err := u.repo.UserState(ctx, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	ctxType, ctxID := contextOf(req)

	// Quota gate — synchronous Redis read-and-increment (HLD §10). Repeating the
	// exact same swipe is idempotent and does not consume quota.
	action := req.Action
	prev, err := u.repo.ExistingAction(ctx, userID, req.TargetID, req.Mode, ctxType, ctxID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	charged := false
	if (action == ActionLike || action == ActionSuperLike) && string(action) != prev {
		if err := u.consumeQuota(ctx, userID, action, isPro); err != nil {
			return nil, err
		}
		charged = true
	}

	scoreFn := func() float64 {
		s, _, err := u.scorer.ScorePair(ctx, userID, req.TargetID, discovery.Mode(req.Mode), req.HackathonID, req.ProjectID)
		if err != nil {
			return 0
		}
		return s
	}
	swipeID, matchID, convID, newMatch, err := u.repo.SwipeAndMatch(ctx, userID, req.TargetID, req.Mode, ctxType, ctxID, action, req.Note, scoreFn)
	if err != nil {
		if charged {
			u.refundQuota(ctx, userID, action)
		}
		return nil, apperror.Internal(err)
	}

	res := &SwipeResult{SwipeID: swipeID, Action: action}
	res.Quota, _ = u.Quota(ctx, userID)

	if matchID > 0 {
		res.Matched = true
		mv, err := u.Get(ctx, userID, matchID)
		if err == nil {
			res.Match = mv
		}
		if newMatch {
			u.bus.Publish(ctx, eventbus.TopicMatchCreated, map[string]any{
				"match_id": matchID, "conversation_id": convID, "user_ids": []uint64{userID, req.TargetID},
				"mode": req.Mode,
			})
		}
	} else if action != ActionSkip && string(action) != prev {
		u.bus.Publish(ctx, eventbus.TopicSwipeLiked, map[string]any{
			"swipe_id": swipeID, "from_user_id": userID, "to_user_id": req.TargetID,
			"action": string(action), "mode": req.Mode, "note": req.Note,
		})
	}
	return res, nil
}

// ---------------------------------------------------------------- requests inbox

func (u *Usecase) Incoming(ctx context.Context, userID uint64, mode, ctxType string, limit, offset int) ([]IncomingRequest, error) {
	rows, err := u.repo.Incoming(ctx, userID, mode, ctxType, limit, offset)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	ids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.SwiperID)
	}
	cards, err := u.profiles.Cards(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]IncomingRequest, 0, len(rows))
	for _, r := range rows {
		card, ok := cards[r.SwiperID]
		if !ok {
			continue
		}
		score, breakdown, err := u.scorer.ScorePair(ctx, userID, r.SwiperID, discovery.Mode(r.Mode), ctxIDIf(r, "hackathon"), ctxIDIf(r, "project"))
		if err != nil {
			score = 0
			breakdown = discovery.ScoreBreakdown{}
		}
		out = append(out, IncomingRequest{
			SwipeID: r.ID, Action: Action(r.Action), Mode: r.Mode, ContextType: r.ContextType, ContextID: r.ContextID,
			Note: r.Note.String, CreatedAt: r.CreatedAt, From: card, Compatibility: score, ScoreBreakdown: breakdown,
		})
	}
	return out, nil
}

// Respond accepts (like back -> match) or rejects (skip) an incoming request.
func (u *Usecase) Respond(ctx context.Context, userID, swipeID uint64, accept bool) (*SwipeResult, error) {
	s, err := u.repo.SwipeByID(ctx, swipeID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.NotFound("request not found")
		}
		return nil, apperror.Internal(err)
	}
	if s.TargetID != userID {
		return nil, apperror.Forbidden("this request was not sent to you")
	}
	req := SwipeRequest{TargetID: s.SwiperID, Mode: s.Mode, Action: ActionSkip}
	switch s.ContextType {
	case "hackathon":
		req.HackathonID = s.ContextID
	case "project":
		req.ProjectID = s.ContextID
	}
	if accept {
		req.Action = ActionLike
	}
	return u.Swipe(ctx, userID, req)
}

// ---------------------------------------------------------------- matches

func (u *Usecase) List(ctx context.Context, userID uint64, mode, ctxType string, limit, offset int) ([]MatchView, error) {
	rows, err := u.repo.ListMatches(ctx, userID, mode, ctxType, limit, offset)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return u.views(ctx, userID, rows)
}

func (u *Usecase) Get(ctx context.Context, userID, id uint64) (*MatchView, error) {
	row, err := u.loadMine(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	views, err := u.views(ctx, userID, []matchRow{*row})
	if err != nil {
		return nil, err
	}
	if len(views) == 0 {
		return nil, apperror.NotFound("match not found")
	}
	return &views[0], nil
}

func (u *Usecase) Unmatch(ctx context.Context, userID, id uint64) error {
	if _, err := u.loadMine(ctx, userID, id); err != nil {
		return err
	}
	if err := u.repo.Unmatch(ctx, id, userID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

// Commit records "yes, I'm working on this with you" (or decline) after chatting.
func (u *Usecase) Commit(ctx context.Context, userID, id uint64, req CommitRequest) (*MatchView, error) {
	row, err := u.loadMine(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	status := "committed"
	if req.Decision == "decline" {
		status = "declined"
	}
	if err := u.repo.UpsertCommitment(ctx, row, userID, status, req.StartsAt, req.EndsAt); err != nil {
		return nil, apperror.Internal(err)
	}
	if status == "committed" {
		u.bus.Publish(ctx, eventbus.TopicMatchCommitted, map[string]any{
			"match_id": id, "user_id": userID, "other_user_id": other(row, userID),
		})
	}
	_ = u.scorer.Invalidate(ctx, userID) // availability changed
	return u.Get(ctx, userID, id)
}

// ---------------------------------------------------------------- quota

func (u *Usecase) Quota(ctx context.Context, userID uint64) (Quota, error) {
	_, _, isPro, err := u.repo.UserState(ctx, userID)
	if err != nil {
		return Quota{}, apperror.Internal(err)
	}
	likeLimit, superLimit := u.limits(isPro)
	likes, _ := u.cache.GetInt(ctx, likeKey(userID))
	supers, _ := u.cache.GetInt(ctx, superKey(userID))
	return Quota{
		LikesUsed: likes, LikesLimit: likeLimit,
		SuperLikesUsed: supers, SuperLikesLimit: superLimit,
		ResetsAt: endOfDayUTC(),
	}, nil
}

func (u *Usecase) limits(isPro bool) (int, int) {
	if isPro {
		return u.quota.ProLikesPerDay, u.quota.ProSuperLikesPerWeek
	}
	return u.quota.LikesPerDay, u.quota.SuperLikesPerWeek
}

func (u *Usecase) consumeQuota(ctx context.Context, userID uint64, action Action, isPro bool) error {
	likeLimit, superLimit := u.limits(isPro)
	key, limit, ttl, label := likeKey(userID), likeLimit, time.Until(endOfDayUTC()), "builds (likes) today"
	if action == ActionSuperLike {
		key, limit, ttl, label = superKey(userID), superLimit, time.Until(endOfWeekUTC()), "super builds this week"
	}
	n, err := u.cache.Incr(ctx, key, ttl)
	if err != nil {
		return apperror.Internal(err)
	}
	if int(n) > limit {
		_ = u.cache.Decr(ctx, key)
		return apperror.TooMany(fmt.Sprintf("you have used all %d %s; browsing (skip) is unlimited", limit, label))
	}
	return nil
}

func (u *Usecase) refundQuota(ctx context.Context, userID uint64, action Action) {
	key := likeKey(userID)
	if action == ActionSuperLike {
		key = superKey(userID)
	}
	_ = u.cache.Decr(ctx, key)
}

func likeKey(userID uint64) string {
	return fmt.Sprintf("quota:like:%d:%s", userID, time.Now().UTC().Format("2006-01-02"))
}

func superKey(userID uint64) string {
	y, w := time.Now().UTC().ISOWeek()
	return fmt.Sprintf("quota:super:%d:%d-W%02d", userID, y, w)
}

func endOfDayUTC() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
}

func endOfWeekUTC() time.Time {
	now := time.Now().UTC()
	daysUntilMonday := (8 - int(now.Weekday())) % 7
	if daysUntilMonday == 0 {
		daysUntilMonday = 7
	}
	return time.Date(now.Year(), now.Month(), now.Day()+daysUntilMonday, 0, 0, 0, 0, time.UTC)
}

// ---------------------------------------------------------------- helpers

func (u *Usecase) loadMine(ctx context.Context, userID, id uint64) (*matchRow, error) {
	row, err := u.repo.GetMatch(ctx, userID, id)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.NotFound("match not found")
		}
		return nil, apperror.Internal(err)
	}
	if row.UserAID != userID && row.UserBID != userID {
		return nil, apperror.Forbidden("not your match")
	}
	return row, nil
}

func (u *Usecase) views(ctx context.Context, userID uint64, rows []matchRow) ([]MatchView, error) {
	ids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, other(&r, userID))
	}
	cards, err := u.profiles.Cards(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]MatchView, 0, len(rows))
	for _, r := range rows {
		card, ok := cards[other(&r, userID)]
		if !ok {
			continue
		}
		v := MatchView{
			ID: r.ID, Mode: r.Mode, ContextType: r.ContextType, ContextID: r.ContextID,
			CompatibilityScore: r.Score, Status: r.Status, CreatedAt: r.CreatedAt, Other: card,
			MyCommitment: nullStr(r.MyCommitment), TheirCommitment: nullStr(r.TheirCommitment),
		}
		if r.ConversationID.Valid {
			v.ConversationID = uint64(r.ConversationID.Int64)
		}
		out = append(out, v)
	}
	return out, nil
}

func other(r *matchRow, me uint64) uint64 {
	if r.UserAID == me {
		return r.UserBID
	}
	return r.UserAID
}

func contextOf(req SwipeRequest) (string, uint64) {
	switch {
	case req.Mode == "hackathon" && req.HackathonID > 0:
		return "hackathon", req.HackathonID
	case req.Mode == "project" && req.ProjectID > 0:
		return "project", req.ProjectID
	default:
		return "general", 0
	}
}

func ctxIDIf(r swipeRow, typ string) uint64 {
	if r.ContextType == typ {
		return r.ContextID
	}
	return 0
}
