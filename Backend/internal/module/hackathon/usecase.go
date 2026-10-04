package hackathon

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/database/mysql"
	"github.com/Atharvmm/KRU/pkg/eventbus"
	"github.com/Atharvmm/KRU/pkg/moderation"
)

type Usecase struct {
	repo *Repository
	bus  eventbus.Bus
}

func NewUsecase(repo *Repository, bus eventbus.Bus) *Usecase { return &Usecase{repo: repo, bus: bus} }

func (u *Usecase) List(ctx context.Context, viewerID uint64, status string, openOnly bool, limit, offset int) ([]View, error) {
	rows, err := u.repo.List(ctx, viewerID, status, openOnly, limit, offset)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return views(rows), nil
}

func (u *Usecase) Mine(ctx context.Context, userID uint64) ([]View, error) {
	rows, err := u.repo.Mine(ctx, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return views(rows), nil
}

func (u *Usecase) Get(ctx context.Context, viewerID, id uint64) (*View, error) {
	h, err := u.repo.Get(ctx, viewerID, id)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.NotFound("hackathon not found")
		}
		return nil, apperror.Internal(err)
	}
	v := h.View()
	return &v, nil
}

func (u *Usecase) Create(ctx context.Context, creatorID uint64, req CreateRequest) (*View, error) {
	if err := moderation.Check(req.Name, req.Description, req.Organizer, req.Location); err != nil {
		return nil, err
	}
	if req.EndsAt.Before(req.StartsAt) {
		return nil, apperror.Validation("ends_at must be after starts_at")
	}
	slug := slugify(req.Name) + "-" + fmt.Sprintf("%d", time.Now().Unix()%100000)
	id, err := u.repo.Create(ctx, creatorID, slug, req)
	if err != nil {
		if mysql.IsDuplicate(err) {
			return nil, apperror.Conflict("a hackathon with this name already exists")
		}
		return nil, apperror.Internal(err)
	}
	// Creator auto-joins.
	_ = u.repo.Join(ctx, id, creatorID, true, "")
	return u.Get(ctx, creatorID, id)
}

func (u *Usecase) Join(ctx context.Context, userID, hackathonID uint64, req JoinRequest) (*View, error) {
	h, err := u.repo.Get(ctx, userID, hackathonID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.NotFound("hackathon not found")
		}
		return nil, apperror.Internal(err)
	}
	if !h.IsRegistrationOpen(time.Now()) {
		if h.Status == "completed" || h.Status == "cancelled" {
			return nil, apperror.Conflict("this hackathon is no longer open")
		}
		return nil, apperror.Conflict("registration deadline has passed")
	}
	looking := true
	if req.LookingForTeam != nil {
		looking = *req.LookingForTeam
	}
	note := strings.TrimSpace(req.Note)
	if err := moderation.Check(note); err != nil {
		return nil, err
	}
	if err := u.repo.Join(ctx, hackathonID, userID, looking, note); err != nil {
		return nil, apperror.Internal(err)
	}
	u.bus.Publish(ctx, eventbus.TopicHackathonJoined, map[string]any{"user_id": userID, "hackathon_id": hackathonID})
	return u.Get(ctx, userID, hackathonID)
}

func (u *Usecase) Leave(ctx context.Context, userID, hackathonID uint64) error {
	ok, err := u.repo.Leave(ctx, hackathonID, userID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !ok {
		return apperror.NotFound("you have not joined this hackathon")
	}
	return nil
}

func (u *Usecase) Participants(ctx context.Context, hackathonID uint64, lookingOnly bool, limit, offset int) ([]Participant, error) {
	rows, err := u.repo.Participants(ctx, hackathonID, lookingOnly, limit, offset)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	for i := range rows {
		rows[i].Avatar = rows[i].AvatarURL.String
		rows[i].NoteText = rows[i].Note.String
		if rows[i].TeamID.Valid {
			t := uint64(rows[i].TeamID.Int64)
			rows[i].Team = &t
		}
	}
	if rows == nil {
		rows = []Participant{}
	}
	return rows, nil
}

// IsParticipant is used by discovery to validate hackathon-mode requests.
func (u *Usecase) IsParticipant(ctx context.Context, hackathonID, userID uint64) (bool, error) {
	return u.repo.IsParticipant(ctx, hackathonID, userID)
}

// IsRegistrationOpen is used by discovery to hide past/closed hackathons.
func (u *Usecase) IsRegistrationOpen(ctx context.Context, hackathonID uint64) (bool, error) {
	h, err := u.repo.Get(ctx, 0, hackathonID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return false, apperror.NotFound("hackathon not found")
		}
		return false, apperror.Internal(err)
	}
	return h.IsRegistrationOpen(time.Now()), nil
}

func views(rows []Hackathon) []View {
	out := make([]View, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.View())
	}
	return out
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonAlnum.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}
