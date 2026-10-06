package profile

import (
	"context"
	"errors"
	"net/http"

	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/database/mysql"
	"github.com/Atharvmm/KRU/pkg/eventbus"
	"github.com/Atharvmm/KRU/pkg/logger"
	"github.com/Atharvmm/KRU/pkg/moderation"
	"github.com/Atharvmm/KRU/pkg/storage"
)

type Usecase struct {
	repo     *Repository
	store    storage.Store
	bus      eventbus.Bus
	maxBytes int64
}

func NewUsecase(repo *Repository, store storage.Store, bus eventbus.Bus, maxUploadMB int64) *Usecase {
	return &Usecase{repo: repo, store: store, bus: bus, maxBytes: maxUploadMB * 1024 * 1024}
}

func (u *Usecase) GetMe(ctx context.Context, userID uint64) (*Me, error) {
	row, err := u.repo.Get(ctx, userID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.NotFound("profile not found")
		}
		return nil, apperror.Internal(err)
	}
	cards, err := u.hydrate(ctx, []Row{*row})
	if err != nil {
		return nil, apperror.Internal(err)
	}
	stats, err := u.repo.Stats(ctx, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &Me{Card: cards[0], Email: row.Email, Phone: row.Phone.String, IsComplete: row.IsComplete, Stats: *stats}, nil
}

// GetCard returns another user's public card.
func (u *Usecase) GetCard(ctx context.Context, userID uint64) (*Card, error) {
	cards, err := u.Cards(ctx, []uint64{userID})
	if err != nil {
		return nil, err
	}
	c, ok := cards[userID]
	if !ok {
		return nil, apperror.NotFound("profile not found")
	}
	return &c, nil
}

// Cards loads hydrated cards for many users; used by discovery, swipes, matches, chat.
func (u *Usecase) Cards(ctx context.Context, userIDs []uint64) (map[uint64]Card, error) {
	rows, err := u.repo.GetMany(ctx, userIDs)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	cards, err := u.hydrate(ctx, rows)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := make(map[uint64]Card, len(cards))
	for _, c := range cards {
		out[c.UserID] = c
	}
	return out, nil
}

func (u *Usecase) Update(ctx context.Context, userID uint64, req UpdateRequest) (*Me, error) {
	if err := moderation.CheckOptional(req.FullName, req.Headline, req.Bio, req.LocationCity, req.LocationCountry); err != nil {
		return nil, err
	}
	if err := u.repo.Update(ctx, userID, req); err != nil {
		return nil, apperror.Internal(err)
	}
	u.bus.Publish(ctx, eventbus.TopicProfileUpdated, map[string]any{"user_id": userID})
	return u.GetMe(ctx, userID)
}

func (u *Usecase) PreparePhotoUpload(ctx context.Context, userID uint64, contentType string, size int64) (storage.UploadIntent, error) {
	intent, err := u.store.PresignPut(ctx, storage.KindAvatar, userID, contentType, size)
	if err != nil {
		return storage.UploadIntent{}, u.storageErr(err)
	}
	return intent, nil
}

func (u *Usecase) CompletePhotoUpload(ctx context.Context, userID uint64, key string) (string, error) {
	url, err := u.store.Confirm(ctx, storage.KindAvatar, userID, key)
	if err != nil {
		return "", u.storageErr(err)
	}
	prev := ""
	if row, err := u.repo.Get(ctx, userID); err == nil && row.AvatarURL.Valid {
		prev = row.AvatarURL.String
	}
	if err := u.repo.SetAvatar(ctx, userID, url); err != nil {
		return "", apperror.Internal(err)
	}
	if prev != url {
		u.discard(ctx, storage.KindAvatar, prev)
	}
	return url, nil
}

func (u *Usecase) PrepareResumeUpload(ctx context.Context, userID uint64, contentType string, size int64) (storage.UploadIntent, error) {
	intent, err := u.store.PresignPut(ctx, storage.KindResume, userID, contentType, size)
	if err != nil {
		return storage.UploadIntent{}, u.storageErr(err)
	}
	return intent, nil
}

func (u *Usecase) CompleteResumeUpload(ctx context.Context, userID uint64, key string) error {
	stored, err := u.store.Confirm(ctx, storage.KindResume, userID, key)
	if err != nil {
		return u.storageErr(err)
	}
	prev := ""
	if row, err := u.repo.Get(ctx, userID); err == nil && row.ResumeURL.Valid {
		prev = row.ResumeURL.String
	}
	if err := u.repo.SetResume(ctx, userID, stored); err != nil {
		return apperror.Internal(err)
	}
	if prev != stored {
		u.discard(ctx, storage.KindResume, prev)
	}
	u.bus.Publish(ctx, eventbus.TopicProfileUpdated, map[string]any{"user_id": userID})
	return nil
}

// ResumeLink returns a short-lived URL for a profile's resume. Any signed-in
// user who can see the card may open it. The PDF itself is not served by the API.
func (u *Usecase) ResumeLink(ctx context.Context, userID uint64) (string, error) {
	row, err := u.repo.Get(ctx, userID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return "", apperror.NotFound("profile not found")
		}
		return "", apperror.Internal(err)
	}
	if !row.ResumeURL.Valid || row.ResumeURL.String == "" {
		return "", apperror.NotFound("resume not found")
	}
	link, err := u.store.PresignGet(ctx, row.ResumeURL.String)
	if err != nil {
		return "", u.storageErr(err)
	}
	return link, nil
}

func (u *Usecase) discard(ctx context.Context, kind, stored string) {
	if stored == "" {
		return
	}
	if err := u.store.DeleteStored(ctx, kind, stored); err != nil {
		logger.FromContext(ctx).Warn("delete replaced upload", "err", err)
	}
}

func (u *Usecase) storageErr(err error) error {
	switch {
	case errors.Is(err, storage.ErrNotConfigured):
		return apperror.New(http.StatusServiceUnavailable, "unavailable", "File storage is not configured")
	case errors.Is(err, storage.ErrTooLarge), errors.Is(err, storage.ErrBadType), errors.Is(err, storage.ErrBadKey), errors.Is(err, storage.ErrMismatch), errors.Is(err, storage.ErrNotFound):
		return apperror.BadRequest(err.Error())
	default:
		return apperror.Internal(err)
	}
}

// hydrate joins rows with their tag sets in a handful of batched queries.
func (u *Usecase) hydrate(ctx context.Context, rows []Row) ([]Card, error) {
	ids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.UserID)
	}
	skills, err := u.repo.SkillsFor(ctx, ids)
	if err != nil {
		return nil, err
	}
	roles, err := u.repo.RolesFor(ctx, ids)
	if err != nil {
		return nil, err
	}
	interests, err := u.repo.InterestsFor(ctx, ids)
	if err != nil {
		return nil, err
	}
	hacks, err := u.repo.HackathonsFor(ctx, ids)
	if err != nil {
		return nil, err
	}
	commits, err := u.repo.CommitmentsFor(ctx, ids)
	if err != nil {
		return nil, err
	}

	cards := make([]Card, 0, len(rows))
	for _, r := range rows {
		legacyResume, hasResume := storage.CardResume(r.ResumeURL.String)
		c := Card{
			UserID:          r.UserID,
			FullName:        r.FullName,
			AvatarURL:       r.AvatarURL.String,
			Headline:        r.Headline.String,
			Bio:             r.Bio.String,
			ExperienceLevel: r.ExperienceLevel,
			LocationCity:    r.LocationCity.String,
			LocationCountry: r.LocationCountry.String,
			IsRemoteOK:      r.IsRemoteOK,
			Availability:    r.Availability,
			LookingFor:      r.LookingFor,
			ProjectIntent:   r.ProjectIntent,
			ResumeURL:       legacyResume,
			HasResume:       hasResume,
			PortfolioURL:    r.PortfolioURL.String,
			GithubURL:       r.GithubURL.String,
			LinkedinURL:     r.LinkedinURL.String,
			IsPro:           r.IsPro,
			Skills:          orEmpty(skills[r.UserID]),
			Roles:           orEmpty(roles[r.UserID]),
			Interests:       orEmpty(interests[r.UserID]),
			Hackathons:      orEmpty(hacks[r.UserID]),
			Commitments:     orEmpty(commits[r.UserID]),
		}
		if r.LastActiveAt.Valid {
			t := r.LastActiveAt.Time
			c.LastActiveAt = &t
		}
		cards = append(cards, c)
	}
	return cards, nil
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
