package types

import "time"

type TeamMember struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

type Team struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

type User struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
	TeamName string `json:"team_name"`
}

type UserShort struct {
	UserID   string `json:"user_id"`
	IsActive bool   `json:"is_active"`
}

type PR struct {
	PR_id              string `json:"pull_request_id"`
	PR_name            string `json:"pull_request_name"`
	Author_id          string `json:"author_id"`
	Status             string `json:"status"`
	Assigned_reviewers []string
}

type PRShort struct {
	PR_id     string `json:"pull_request_id"`
	PR_name   string `json:"pull_request_name"`
	Author_id string `json:"author_id"`
}

type PR_id struct {
	ID string `json:"pull_request_id"`
}

type PR_Merge struct {
	PR_id              string     `json:"pull_request_id"`
	PR_name            string     `json:"pull_request_name"`
	Author_id          string     `json:"author_id"`
	Status             string     `json:"status"`
	MergedAt           *time.Time `json:"mergedAt,omitempty"`
	Assigned_reviewers []string
}

type Reassign struct {
	PR_id         string `json:"pull_request_id"`
	OldReviewerId string `json:"old_reviewer_id"`
}

type PR_GET struct {
	PR_id     string `json:"pull_request_id"`
	PR_name   string `json:"pull_request_name"`
	Author_id string `json:"author_id"`
	Status    string `json:"status"`
}
