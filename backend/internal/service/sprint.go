package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ali-samuel/ally/internal/model"
	db "github.com/ali-samuel/ally/internal/repository/db"
)

var (
	ErrSprintNotFound       = errors.New("sprint not found")
	ErrActiveSprintExists   = errors.New("project already has an active sprint")
	ErrInvalidSprintRequest = errors.New("invalid sprint request")
	ErrIssueNotInSprint     = errors.New("issue is not assigned to this sprint")
)

type SprintService struct {
	queries *db.Queries
}

func NewSprintService(queries *db.Queries) *SprintService {
	return &SprintService{queries: queries}
}

func (s *SprintService) authorizeProject(
	ctx context.Context,
	project db.Project,
	requesterID string,
	requireMember bool,
) error {
	userUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return ErrForbidden
	}

	member, err := s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: project.WorkspaceID,
		UserID:      userUUID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrForbidden
	}
	if err != nil {
		return fmt.Errorf("checking sprint workspace membership: %w", err)
	}

	if requireMember {
		roleLevel := map[string]int{
			"viewer": 1,
			"member": 2,
			"admin":  3,
		}
		if roleLevel[member.Role] < roleLevel["member"] {
			return ErrForbidden
		}
	}

	return nil
}

func (s *SprintService) getAuthorizedProject(
	ctx context.Context,
	projectID string,
	requesterID string,
	requireMember bool,
) (db.Project, error) {
	projectUUID, err := uuid.Parse(projectID)
	if err != nil {
		return db.Project{}, ErrProjectNotFound
	}

	project, err := s.queries.GetProjectByID(ctx, projectUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Project{}, ErrProjectNotFound
	}
	if err != nil {
		return db.Project{}, fmt.Errorf("getting sprint project: %w", err)
	}

	if err := s.authorizeProject(ctx, project, requesterID, requireMember); err != nil {
		return db.Project{}, err
	}

	return project, nil
}

func (s *SprintService) getAuthorizedSprint(
	ctx context.Context,
	sprintID string,
	requesterID string,
	requireMember bool,
) (db.Sprint, error) {
	sprintUUID, err := uuid.Parse(sprintID)
	if err != nil {
		return db.Sprint{}, ErrSprintNotFound
	}

	sprint, err := s.queries.GetSprintByID(ctx, sprintUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Sprint{}, ErrSprintNotFound
	}
	if err != nil {
		return db.Sprint{}, fmt.Errorf("getting sprint: %w", err)
	}

	project, err := s.queries.GetProjectByID(ctx, sprint.ProjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Sprint{}, ErrProjectNotFound
	}
	if err != nil {
		return db.Sprint{}, fmt.Errorf("getting sprint project: %w", err)
	}

	if err := s.authorizeProject(ctx, project, requesterID, requireMember); err != nil {
		return db.Sprint{}, err
	}

	return sprint, nil
}

func parseSprintDate(value *string) (sql.NullTime, error) {
	if value == nil {
		return sql.NullTime{}, nil
	}

	parsed, err := time.Parse("2006-01-02", *value)
	if err != nil {
		return sql.NullTime{}, ErrInvalidSprintRequest
	}

	return sql.NullTime{
		Time:  parsed,
		Valid: true,
	}, nil
}

func validateSprintDates(startDate, endDate sql.NullTime) error {
	if startDate.Valid && endDate.Valid && endDate.Time.Before(startDate.Time) {
		return ErrInvalidSprintRequest
	}
	return nil
}

func (s *SprintService) Create(
	ctx context.Context,
	projectID string,
	requesterID string,
	req model.CreateSprintRequest,
) (*model.SprintResponse, error) {
	project, err := s.getAuthorizedProject(ctx, projectID, requesterID, true)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 100 {
		return nil, ErrInvalidSprintRequest
	}

	startDate, err := parseSprintDate(req.StartDate)
	if err != nil {
		return nil, err
	}
	endDate, err := parseSprintDate(req.EndDate)
	if err != nil {
		return nil, err
	}
	if err := validateSprintDates(startDate, endDate); err != nil {
		return nil, err
	}

	params := db.CreateSprintParams{
		ProjectID: project.ID,
		Name:      name,
		Goal: sql.NullString{
			String: req.Goal,
			Valid:  req.Goal != "",
		},
		StartDate: startDate,
		EndDate:   endDate,
		Status:    "planned",
	}

	sprint, err := s.queries.CreateSprint(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating sprint: %w", err)
	}

	return toSprintResponse(sprint), nil
}

func (s *SprintService) GetByID(
	ctx context.Context,
	sprintID string,
	requesterID string,
) (*model.SprintResponse, error) {
	sprint, err := s.getAuthorizedSprint(ctx, sprintID, requesterID, false)
	if err != nil {
		return nil, err
	}

	return toSprintResponse(sprint), nil
}

func (s *SprintService) ListByProject(
	ctx context.Context,
	projectID string,
	requesterID string,
) ([]model.SprintResponse, error) {
	project, err := s.getAuthorizedProject(ctx, projectID, requesterID, false)
	if err != nil {
		return nil, err
	}

	sprints, err := s.queries.ListSprintsByProject(ctx, project.ID)
	if err != nil {
		return nil, fmt.Errorf("listing sprints: %w", err)
	}

	result := make([]model.SprintResponse, len(sprints))
	for i, sprint := range sprints {
		result[i] = *toSprintResponse(sprint)
	}

	return result, nil
}

func (s *SprintService) Update(
	ctx context.Context,
	sprintID string,
	requesterID string,
	req model.UpdateSprintRequest,
) (*model.SprintResponse, error) {
	current, err := s.getAuthorizedSprint(ctx, sprintID, requesterID, true)
	if err != nil {
		return nil, err
	}

	if req.Name == nil &&
		req.Goal == nil &&
		req.StartDate == nil &&
		req.EndDate == nil &&
		req.Status == nil {
		return nil, ErrInvalidSprintRequest
	}

	name := ""
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
		if len(name) < 2 || len(name) > 100 {
			return nil, ErrInvalidSprintRequest
		}
	}

	startDate := sql.NullTime{}
	if req.StartDate != nil {
		startDate, err = parseSprintDate(req.StartDate)
		if err != nil {
			return nil, err
		}
	} else if current.StartDate.Valid {
		startDate = current.StartDate
	}

	endDate := sql.NullTime{}
	if req.EndDate != nil {
		endDate, err = parseSprintDate(req.EndDate)
		if err != nil {
			return nil, err
		}
	} else if current.EndDate.Valid {
		endDate = current.EndDate
	}

	if err := validateSprintDates(startDate, endDate); err != nil {
		return nil, err
	}

	status := ""
	if req.Status != nil {
		switch *req.Status {
		case "planned", "active", "completed":
			status = *req.Status
		default:
			return nil, ErrInvalidSprintRequest
		}
	}

	if status == "active" && current.Status != "active" {
		activeSprint, activeErr := s.queries.GetActiveSprintByProject(ctx, current.ProjectID)
		if activeErr == nil && activeSprint.ID != current.ID {
			return nil, ErrActiveSprintExists
		}
		if activeErr != nil && !errors.Is(activeErr, sql.ErrNoRows) {
			return nil, fmt.Errorf("checking active sprint: %w", activeErr)
		}
	}

	params := db.UpdateSprintParams{
		ID:      current.ID,
		Column2: name,
		Column6: status,
	}

	if req.Goal != nil {
		params.Goal = sql.NullString{
			String: *req.Goal,
			Valid:  true,
		}
	}
	if req.StartDate != nil {
		params.StartDate = startDate
	}
	if req.EndDate != nil {
		params.EndDate = endDate
	}

	updated, err := s.queries.UpdateSprint(ctx, params)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSprintNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "idx_sprints_one_active_per_project" {
			return nil, ErrActiveSprintExists
		}
		return nil, fmt.Errorf("updating sprint: %w", err)
	}

	return toSprintResponse(updated), nil
}

func (s *SprintService) AddIssue(
	ctx context.Context,
	sprintID string,
	issueID string,
	requesterID string,
) error {
	sprint, err := s.getAuthorizedSprint(ctx, sprintID, requesterID, true)
	if err != nil {
		return err
	}

	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return ErrIssueNotFound
	}

	issue, err := s.queries.GetIssueByID(ctx, issueUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrIssueNotFound
	}
	if err != nil {
		return fmt.Errorf("getting issue for sprint: %w", err)
	}

	if issue.ProjectID != sprint.ProjectID {
		return ErrInvalidSprintRequest
	}

	return s.queries.AddIssueToSprint(ctx, db.AddIssueToSprintParams{
		SprintID: uuid.NullUUID{
			UUID:  sprint.ID,
			Valid: true,
		},
		ID: issue.ID,
	})
}

func (s *SprintService) RemoveIssue(
	ctx context.Context,
	sprintID string,
	issueID string,
	requesterID string,
) error {
	sprint, err := s.getAuthorizedSprint(ctx, sprintID, requesterID, true)
	if err != nil {
		return err
	}

	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return ErrIssueNotFound
	}

	issue, err := s.queries.GetIssueByID(ctx, issueUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrIssueNotFound
	}
	if err != nil {
		return fmt.Errorf("getting issue for sprint removal: %w", err)
	}

	if issue.ProjectID != sprint.ProjectID {
		return ErrInvalidSprintRequest
	}

	rowsAffected, err := s.queries.RemoveIssueFromSprint(ctx, db.RemoveIssueFromSprintParams{
		ID: issue.ID,
		SprintID: uuid.NullUUID{
			UUID:  sprint.ID,
			Valid: true,
		},
	})
	if err != nil {
		return fmt.Errorf("removing issue from sprint: %w", err)
	}
	if rowsAffected == 0 {
		return ErrIssueNotInSprint
	}

	return nil
}

func toSprintResponse(sprint db.Sprint) *model.SprintResponse {
	response := &model.SprintResponse{
		ID:        sprint.ID.String(),
		ProjectID: sprint.ProjectID.String(),
		Name:      sprint.Name,
		Status:    sprint.Status,
		CreatedAt: sprint.CreatedAt,
		UpdatedAt: sprint.UpdatedAt,
	}

	if sprint.Goal.Valid {
		response.Goal = &sprint.Goal.String
	}
	if sprint.StartDate.Valid {
		response.StartDate = &sprint.StartDate.Time
	}
	if sprint.EndDate.Valid {
		response.EndDate = &sprint.EndDate.Time
	}

	return response
}
