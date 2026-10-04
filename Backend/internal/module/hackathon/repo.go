package hackathon

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type Repository struct{ db *sqlx.DB }

func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

const cols = `h.id, h.name, h.slug, h.description, h.organizer, h.website_url, h.location, h.is_online,
	h.starts_at, h.ends_at, h.registration_deadline, h.max_team_size, h.status, h.created_by, h.created_at,
	(SELECT COUNT(*) FROM hackathon_participants hp WHERE hp.hackathon_id = h.id) AS participant_count,
	EXISTS (SELECT 1 FROM hackathon_participants hp2 WHERE hp2.hackathon_id = h.id AND hp2.user_id = ?) AS joined`

func (r *Repository) List(ctx context.Context, viewerID uint64, status string, openOnly bool, limit, offset int) ([]Hackathon, error) {
	var out []Hackathon
	openFlag := 0
	if openOnly {
		openFlag = 1
	}
	// openOnly: still accepting registration (deadline if set, otherwise starts_at).
	err := r.db.SelectContext(ctx, &out, `SELECT `+cols+` FROM hackathons h
		WHERE (? = '' OR h.status = ?) AND h.status <> 'cancelled'
		AND (? = 0 OR (
			h.status NOT IN ('completed', 'cancelled')
			AND COALESCE(h.registration_deadline, h.starts_at) >= NOW(3)
		))
		ORDER BY h.starts_at ASC LIMIT ? OFFSET ?`, viewerID, status, status, openFlag, limit, offset)
	return out, err
}

func (r *Repository) Mine(ctx context.Context, userID uint64) ([]Hackathon, error) {
	var out []Hackathon
	err := r.db.SelectContext(ctx, &out, `SELECT `+cols+` FROM hackathons h
		JOIN hackathon_participants me ON me.hackathon_id = h.id AND me.user_id = ?
		ORDER BY h.starts_at ASC`, userID, userID)
	return out, err
}

func (r *Repository) Get(ctx context.Context, viewerID, id uint64) (*Hackathon, error) {
	var h Hackathon
	err := r.db.GetContext(ctx, &h, `SELECT `+cols+` FROM hackathons h WHERE h.id = ?`, viewerID, id)
	if err != nil {
		return nil, err
	}
	return &h, nil
}

func (r *Repository) Create(ctx context.Context, creatorID uint64, slug string, req CreateRequest) (uint64, error) {
	isOnline := true
	if req.IsOnline != nil {
		isOnline = *req.IsOnline
	}
	maxTeam := req.MaxTeamSize
	if maxTeam == 0 {
		maxTeam = 4
	}
	res, err := r.db.ExecContext(ctx, `INSERT INTO hackathons
		(name, slug, description, organizer, website_url, location, is_online, starts_at, ends_at, registration_deadline, max_team_size, created_by)
		VALUES (?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, ?, ?, ?)`,
		req.Name, slug, req.Description, req.Organizer, req.WebsiteURL, req.Location, isOnline,
		req.StartsAt.UTC(), req.EndsAt.UTC(), req.RegistrationDeadline, maxTeam, creatorID)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *Repository) Join(ctx context.Context, hackathonID, userID uint64, lookingForTeam bool, note string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO hackathon_participants (hackathon_id, user_id, looking_for_team, note)
		VALUES (?, ?, ?, NULLIF(?, ''))
		ON DUPLICATE KEY UPDATE looking_for_team = VALUES(looking_for_team), note = VALUES(note)`,
		hackathonID, userID, lookingForTeam, note)
	return err
}

func (r *Repository) Leave(ctx context.Context, hackathonID, userID uint64) (bool, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM hackathon_participants WHERE hackathon_id = ? AND user_id = ?`, hackathonID, userID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *Repository) Participants(ctx context.Context, hackathonID uint64, lookingOnly bool, limit, offset int) ([]Participant, error) {
	var out []Participant
	err := r.db.SelectContext(ctx, &out, `SELECT hp.user_id, u.full_name, u.avatar_url, hp.looking_for_team, hp.note, hp.team_id, hp.joined_at
		FROM hackathon_participants hp JOIN users u ON u.id = hp.user_id
		WHERE hp.hackathon_id = ? AND u.status = 'active' AND u.is_flagged = 0 AND (? = 0 OR hp.looking_for_team = 1)
		ORDER BY hp.joined_at DESC LIMIT ? OFFSET ?`, hackathonID, lookingOnly, limit, offset)
	return out, err
}

func (r *Repository) IsParticipant(ctx context.Context, hackathonID, userID uint64) (bool, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT COUNT(*) FROM hackathon_participants WHERE hackathon_id = ? AND user_id = ?`, hackathonID, userID)
	return n > 0, err
}
