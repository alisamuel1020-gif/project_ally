package model

import "time"

type CreateSprintRequest struct {
	Name      string  `json:"name"       validate:"required,min=2,max=100"`
	Goal      string  `json:"goal"`
	StartDate *string `json:"start_date" validate:"omitempty"`
	EndDate   *string `json:"end_date"   validate:"omitempty"`
}

type UpdateSprintRequest struct {
	Name      *string `json:"name"       validate:"omitempty,min=2,max=100"`
	Goal      *string `json:"goal"`
	StartDate *string `json:"start_date" validate:"omitempty"`
	EndDate   *string `json:"end_date"   validate:"omitempty"`
	Status    *string `json:"status"     validate:"omitempty,oneof=planned active completed"`
}

type SprintResponse struct {
	ID        string     `json:"id"`
	ProjectID string     `json:"project_id"`
	Name      string     `json:"name"`
	Goal      *string    `json:"goal"`
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
