package workspace

import (
	"context"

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

// ---------------------------------------------------------------- teams

func (u *Usecase) CreateTeam(ctx context.Context, creatorID uint64, req CreateTeamRequest) (*TeamView, error) {
	if err := moderation.Check(req.Name, req.Description); err != nil {
		return nil, err
	}
	teamID, convID, err := u.repo.CreateTeam(ctx, creatorID, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	invitees := filterOut(req.MemberIDs, creatorID)
	if len(invitees) > 0 {
		u.bus.Publish(ctx, eventbus.TopicTeamInvited, map[string]any{
			"team_id": teamID, "conversation_id": convID, "team_name": req.Name, "inviter_id": creatorID, "user_ids": invitees,
		})
	}
	return u.GetTeam(ctx, creatorID, teamID)
}

func (u *Usecase) GetTeam(ctx context.Context, viewerID, teamID uint64) (*TeamView, error) {
	t, err := u.loadTeam(ctx, viewerID, teamID)
	if err != nil {
		return nil, err
	}
	if !t.MyStatus.Valid || (t.MyStatus.String != "active" && t.MyStatus.String != "invited") {
		return nil, apperror.Forbidden("you are not a member of this team")
	}
	return u.view(ctx, t)
}

func (u *Usecase) MyTeams(ctx context.Context, userID uint64) ([]TeamView, error) {
	rows, err := u.repo.MyTeams(ctx, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := make([]TeamView, 0, len(rows))
	for i := range rows {
		v, err := u.view(ctx, &rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, nil
}

func (u *Usecase) Invite(ctx context.Context, userID, teamID uint64, req InviteRequest) (*TeamView, error) {
	t, err := u.loadTeam(ctx, userID, teamID)
	if err != nil {
		return nil, err
	}
	if t.MyStatus.String != "active" {
		return nil, apperror.Forbidden("only active team members can invite")
	}
	invitees := filterOut(req.UserIDs, userID)
	if err := u.repo.Invite(ctx, t, userID, invitees); err != nil {
		return nil, apperror.Internal(err)
	}
	if len(invitees) > 0 {
		convID := uint64(0)
		if t.ConversationID.Valid {
			convID = uint64(t.ConversationID.Int64)
		}
		u.bus.Publish(ctx, eventbus.TopicTeamInvited, map[string]any{
			"team_id": teamID, "conversation_id": convID, "team_name": t.Name, "inviter_id": userID, "user_ids": invitees,
		})
	}
	return u.GetTeam(ctx, userID, teamID)
}

func (u *Usecase) Respond(ctx context.Context, userID, teamID uint64, accept bool) (*TeamView, error) {
	t, err := u.loadTeam(ctx, userID, teamID)
	if err != nil {
		return nil, err
	}
	ok, err := u.repo.Respond(ctx, t, userID, accept)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if !ok {
		return nil, apperror.NotFound("no pending invitation for this team")
	}
	if !accept {
		return &TeamView{ID: teamID, Name: t.Name, MyStatus: "declined", Members: []Member{}}, nil
	}
	return u.GetTeam(ctx, userID, teamID)
}

func (u *Usecase) Leave(ctx context.Context, userID, teamID uint64) error {
	t, err := u.loadTeam(ctx, userID, teamID)
	if err != nil {
		return err
	}
	if t.MyStatus.String != "active" {
		return apperror.NotFound("you are not an active member of this team")
	}
	if err := u.repo.Leave(ctx, t, userID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

// ---------------------------------------------------------------- kanban

func (u *Usecase) GetWorkspace(ctx context.Context, userID, workspaceID uint64) (*WorkspaceView, error) {
	w, err := u.repo.GetWorkspace(ctx, workspaceID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.NotFound("workspace not found")
		}
		return nil, apperror.Internal(err)
	}
	if err := u.requireMember(ctx, w.TeamID, userID); err != nil {
		return nil, err
	}
	boards, err := u.repo.Boards(ctx, workspaceID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &WorkspaceView{ID: w.ID, TeamID: w.TeamID, Name: w.Name, Description: w.Description.String, Boards: boards}, nil
}

func (u *Usecase) CreateBoard(ctx context.Context, userID, workspaceID uint64, req CreateBoardRequest) (*WorkspaceView, error) {
	if err := moderation.Check(req.Name); err != nil {
		return nil, err
	}
	w, err := u.repo.GetWorkspace(ctx, workspaceID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.NotFound("workspace not found")
		}
		return nil, apperror.Internal(err)
	}
	if err := u.requireMember(ctx, w.TeamID, userID); err != nil {
		return nil, err
	}
	if _, err := u.repo.CreateBoard(ctx, workspaceID, req.Name); err != nil {
		return nil, apperror.Internal(err)
	}
	return u.GetWorkspace(ctx, userID, workspaceID)
}

func (u *Usecase) CreateColumn(ctx context.Context, userID, boardID uint64, req CreateColumnRequest) (*WorkspaceView, error) {
	if err := moderation.Check(req.Name); err != nil {
		return nil, err
	}
	teamID, wsID, err := u.repo.TeamIDForBoard(ctx, boardID)
	if err != nil {
		return nil, notFoundOrInternal(err, "board not found")
	}
	if err := u.requireMember(ctx, teamID, userID); err != nil {
		return nil, err
	}
	if _, err := u.repo.CreateColumn(ctx, boardID, req.Name); err != nil {
		return nil, apperror.Internal(err)
	}
	return u.GetWorkspace(ctx, userID, wsID)
}

func (u *Usecase) DeleteColumn(ctx context.Context, userID, columnID uint64) error {
	teamID, _, err := u.repo.TeamIDForColumn(ctx, columnID)
	if err != nil {
		return notFoundOrInternal(err, "column not found")
	}
	if err := u.requireMember(ctx, teamID, userID); err != nil {
		return err
	}
	if err := u.repo.DeleteColumn(ctx, columnID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (u *Usecase) CreateCard(ctx context.Context, userID, columnID uint64, req CreateCardRequest) (*Card, error) {
	if err := moderation.Check(req.Title, req.Description); err != nil {
		return nil, err
	}
	teamID, boardID, err := u.repo.TeamIDForColumn(ctx, columnID)
	if err != nil {
		return nil, notFoundOrInternal(err, "column not found")
	}
	if err := u.requireMember(ctx, teamID, userID); err != nil {
		return nil, err
	}
	if req.AssigneeID != nil && *req.AssigneeID > 0 {
		if err := u.requireMember(ctx, teamID, *req.AssigneeID); err != nil {
			return nil, apperror.Validation("assignee must be an active team member")
		}
	}
	id, err := u.repo.CreateCard(ctx, boardID, columnID, userID, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	card, err := u.repo.GetCard(ctx, id)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return card, nil
}

func (u *Usecase) UpdateCard(ctx context.Context, userID, cardID uint64, req UpdateCardRequest) (*Card, error) {
	if err := moderation.CheckOptional(req.Title, req.Description); err != nil {
		return nil, err
	}
	teamID, err := u.repo.TeamIDForCard(ctx, cardID)
	if err != nil {
		return nil, notFoundOrInternal(err, "card not found")
	}
	if err := u.requireMember(ctx, teamID, userID); err != nil {
		return nil, err
	}
	if req.ColumnID != nil {
		colTeam, _, err := u.repo.TeamIDForColumn(ctx, *req.ColumnID)
		if err != nil || colTeam != teamID {
			return nil, apperror.Validation("target column does not belong to this team")
		}
	}
	if req.AssigneeID != nil && *req.AssigneeID > 0 {
		if err := u.requireMember(ctx, teamID, *req.AssigneeID); err != nil {
			return nil, apperror.Validation("assignee must be an active team member")
		}
	}
	if err := u.repo.UpdateCard(ctx, cardID, req); err != nil {
		return nil, apperror.Internal(err)
	}
	card, err := u.repo.GetCard(ctx, cardID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return card, nil
}

func (u *Usecase) DeleteCard(ctx context.Context, userID, cardID uint64) error {
	teamID, err := u.repo.TeamIDForCard(ctx, cardID)
	if err != nil {
		return notFoundOrInternal(err, "card not found")
	}
	if err := u.requireMember(ctx, teamID, userID); err != nil {
		return err
	}
	if err := u.repo.DeleteCard(ctx, cardID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

// ---------------------------------------------------------------- helpers

func (u *Usecase) loadTeam(ctx context.Context, viewerID, teamID uint64) (*Team, error) {
	t, err := u.repo.GetTeam(ctx, viewerID, teamID)
	if err != nil {
		return nil, notFoundOrInternal(err, "team not found")
	}
	return t, nil
}

func (u *Usecase) requireMember(ctx context.Context, teamID, userID uint64) error {
	s, err := u.repo.MemberStatus(ctx, teamID, userID)
	if err != nil {
		return apperror.Internal(err)
	}
	if s != "active" {
		return apperror.Forbidden("you are not an active member of this team")
	}
	return nil
}

func (u *Usecase) view(ctx context.Context, t *Team) (*TeamView, error) {
	members, err := u.repo.Members(ctx, t.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if members == nil {
		members = []Member{}
	}
	v := &TeamView{
		ID: t.ID, Name: t.Name, Description: t.Description.String, CreatedBy: t.CreatedBy, Status: t.Status,
		MyStatus: t.MyStatus.String, MyRole: t.MyRole.String, Members: members, CreatedAt: t.CreatedAt,
	}
	if t.ProjectID.Valid {
		v.ProjectID = uint64(t.ProjectID.Int64)
	}
	if t.HackathonID.Valid {
		v.HackathonID = uint64(t.HackathonID.Int64)
	}
	if t.ConversationID.Valid {
		v.ConversationID = uint64(t.ConversationID.Int64)
	}
	if t.WorkspaceID.Valid {
		v.WorkspaceID = uint64(t.WorkspaceID.Int64)
	}
	return v, nil
}

func notFoundOrInternal(err error, msg string) error {
	if mysql.IsNoRows(err) {
		return apperror.NotFound(msg)
	}
	return apperror.Internal(err)
}

func filterOut(ids []uint64, exclude uint64) []uint64 {
	out := make([]uint64, 0, len(ids))
	seen := map[uint64]struct{}{}
	for _, id := range ids {
		if id == exclude || id == 0 {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
