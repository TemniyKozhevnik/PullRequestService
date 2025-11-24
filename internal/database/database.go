package database

import (
	"PR_service/internal/config"
	"PR_service/internal/types"
	"context"
	"fmt"
	"math/rand"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
	Err  error
}

func NewDB(config *config.Config) *DB {
	database_url := makeDatabaseURL(config)

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, database_url)
	if err != nil {
		return (&DB{
			Pool: nil,
			Err:  fmt.Errorf("unable to create pool: %w", err),
		})
	}

	if err := pool.Ping(ctx); err != nil {
		return (&DB{
			Pool: nil,
			Err:  fmt.Errorf("unable to connect: %w", err),
		})
	}

	return (&DB{
		Pool: pool,
		Err:  nil,
	})
}

func (db *DB) CreateTeamWithMembers(ctx context.Context, team *types.Team) error {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO teams (team_name)
		VALUES ($1);
	`

	_, err = db.Pool.Exec(ctx, query, team.TeamName)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return fmt.Errorf("team_name already exists")
		}
		return fmt.Errorf("failed to insert team: %w", err)
	}

	query = `
		INSERT INTO users (user_id, username, is_active, team_name)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE
		SET
			username = EXCLUDED.username,
			is_active = EXCLUDED.is_active,
			team_name = EXCLUDED.team_name;
	`

	for _, m := range team.Members {
		_, err := db.Pool.Exec(ctx, query, m.UserID, m.Username, m.IsActive, team.TeamName)
		if err != nil {
			return fmt.Errorf("failed to upset user '%s': %w", m.UserID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

func (db *DB) GetTeam(ctx context.Context, teamName string) (*types.Team, error) {
	query := `
		SELECT user_id, username, is_active FROM users
		WHERE team_name = ($1);
	`

	rows, err := db.Pool.Query(ctx, query, teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to get team members: %w", err)
	}
	defer rows.Close()

	team := &types.Team{
		TeamName: teamName,
		Members:  []types.TeamMember{},
	}

	for rows.Next() {
		var m types.TeamMember
		if err := rows.Scan(&m.UserID, &m.Username, &m.IsActive); err != nil {
			return nil, fmt.Errorf("failed to scan member: %w", err)
		}
		team.Members = append(team.Members, m)
	}

	if len(team.Members) == 0 {
		var exists int
		query := "SELECT 1 FROM teams WHERE team_name = $1"

		err := db.Pool.QueryRow(ctx, query, teamName).Scan(&exists)
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("team not found")
		}
		if err != nil {
			return nil, fmt.Errorf("failed to check team existence: %w", err)
		}
	}

	return team, nil
}

func (db *DB) SetActive(ctx context.Context, user_id string, is_active bool) (*types.User, error) {
	query := `
		UPDATE users set is_active = ($1)
		WHERE user_id = ($2);
	`

	_, err := db.Pool.Exec(ctx, query, is_active, user_id)
	if err != nil {
		return nil, fmt.Errorf("failed to update active flag: %w", err)
	}

	query = `
		SELECT user_id, username, is_active, team_name FROM users
		WHERE user_id = ($1)
	`

	rows := db.Pool.QueryRow(ctx, query, user_id)

	user := &types.User{}

	err = rows.Scan(&user.UserID, &user.Username, &user.IsActive, &user.TeamName)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}

		return nil, fmt.Errorf("failed to scan user: %w", err)
	}

	return user, nil
}

func (db *DB) CreatePullRequest(ctx context.Context, pull_request_id, pull_request_name, author_id string) (*types.PR, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		SELECT user_id, team_name, is_active FROM users
		WHERE user_id = ($1)
	`

	row := tx.QueryRow(ctx, query, author_id)

	user := &types.User{}

	err = row.Scan(&user.UserID, &user.TeamName, &user.IsActive)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("author not found")
		}

		return nil, fmt.Errorf("failed to scan user: %w", err)
	}

	if !user.IsActive {
		return nil, fmt.Errorf("author is not active")
	}

	query = `
		SELECT user_id, is_active FROM users
		WHERE user_id != ($1) and team_name = ($2)
	`

	rows, err := tx.Query(ctx, query, author_id, user.TeamName)
	if err != nil {
		return nil, fmt.Errorf("failed to get team members: %w", err)
	}
	defer rows.Close()

	members := []string{}

	for rows.Next() {
		var m types.UserShort
		if err := rows.Scan(&m.UserID, &m.IsActive); err != nil {
			return nil, fmt.Errorf("failed to scan member: %w", err)
		}
		if m.IsActive {
			members = append(members, m.UserID)
		}
	}

	if len(members) > 2 {
		members = pickTwoRandom(members)
	}

	query = `
		INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id , status)
		VALUES ($1, $2, $3, $4)
	`

	_, err = tx.Exec(ctx, query, pull_request_id, pull_request_name, author_id, "OPEN")
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return nil, fmt.Errorf("pull request already exists")
		}

		return nil, fmt.Errorf("failed to create pull request: %w", err)
	}

	query = `
		INSERT INTO pull_request_reviewers (pr_id, user_id)
		VALUES ($1, $2)
	`

	for _, user := range members {
		_, err = tx.Exec(ctx, query, pull_request_id, user)
		if err != nil {
			return nil, fmt.Errorf("failed to add reviewer: %s, error: %w", user, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	pr := &types.PR{
		PR_id:              pull_request_id,
		PR_name:            pull_request_name,
		Author_id:          author_id,
		Status:             "OPEN",
		Assigned_reviewers: members,
	}

	return pr, nil
}

func (db *DB) SetMerge(ctx context.Context, pull_request_id string) (*types.PR_Merge, error) {
	query := `
		UPDATE pull_requests set status = ($1), merged_at = NOW()
		WHERE pull_request_id = ($2)
	`

	_, err := db.Pool.Exec(ctx, query, "MERGED", pull_request_id)
	if err != nil {
		return nil, fmt.Errorf("failed to update pr status: %w", err)
	}

	query = `
		SELECT pull_request_id, pull_request_name, author_id, status, merged_at FROM pull_requests
		WHERE pull_request_id = ($1)
	`

	row := db.Pool.QueryRow(ctx, query, pull_request_id)

	pr := &types.PR_Merge{}

	err = row.Scan(&pr.PR_id, &pr.PR_name, &pr.Author_id, &pr.Status, &pr.MergedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("pr not found")
		}

		return nil, fmt.Errorf("failed to scan pr: %w", err)
	}

	query = `
		SELECT user_id FROM pull_request_reviewers
		WHERE pr_id = ($1)
	`

	rows, err := db.Pool.Query(ctx, query, pull_request_id)
	if err != nil {
		return nil, fmt.Errorf("failed to get reviewers: %w", err)
	}
	defer rows.Close()

	members := []string{}

	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			return nil, fmt.Errorf("failed to scan reviewer: %w", err)
		}
		members = append(members, m)
	}

	pr.Assigned_reviewers = members

	return pr, nil
}

func (db *DB) Reassign(ctx context.Context, pull_request_id, old_reviewer_id string) (*types.PR, string, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		SELECT user_id FROM users
		WHERE user_id = ($1);
	`
	var userID string
	err = tx.QueryRow(ctx, query, old_reviewer_id).Scan(&userID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, "", fmt.Errorf("user not found")
		}

		return nil, "", fmt.Errorf("failed to scan user: %w", err)
	}

	query = `
		SELECT pull_request_id, pull_request_name, author_id, status FROM pull_requests
		WHERE pull_request_id = ($1)
	`

	row := tx.QueryRow(ctx, query, pull_request_id)

	pr := &types.PR{}

	err = row.Scan(&pr.PR_id, &pr.PR_name, &pr.Author_id, &pr.Status)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, "", fmt.Errorf("pr not found")
		}

		return nil, "", fmt.Errorf("failed to scan pr: %w", err)
	}

	if pr.Status == "MERGED" {
		return nil, "", fmt.Errorf("pr is merged")
	}

	query = `
		SELECT user_id FROM pull_request_reviewers
		WHERE pr_id = ($1)
	`

	rows, err := tx.Query(ctx, query, pull_request_id)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get reviewers: %w", err)
	}
	defer rows.Close()

	members := []string{}

	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			return nil, "", fmt.Errorf("failed to scan reviewer: %w", err)
		}
		members = append(members, m)
	}

	flag := false
	for _, value := range members {
		if value == old_reviewer_id {
			flag = true
			break
		}
	}
	if !flag {
		return nil, "", fmt.Errorf("user not assigned")
	}

	query = `
		SELECT user_id, team_name, is_active FROM users
		WHERE user_id = ($1)
	`

	row = tx.QueryRow(ctx, query, pr.Author_id)

	author := &types.User{}

	err = row.Scan(&author.UserID, &author.TeamName, &author.IsActive)
	if err != nil {
		return nil, "", fmt.Errorf("failed to scan user: %w", err)
	}

	query = `
		SELECT user_id, is_active FROM users
		WHERE user_id != ($1) and team_name = ($2)
	`

	rows, err = tx.Query(ctx, query, author.UserID, author.TeamName)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get team members: %w", err)
	}
	defer rows.Close()

	freeMembers := []string{}

	for rows.Next() {
		var m types.UserShort
		if err := rows.Scan(&m.UserID, &m.IsActive); err != nil {
			return nil, "", fmt.Errorf("failed to scan member: %w", err)
		}
		if m.IsActive {
			freeMembers = append(freeMembers, m.UserID)
		}
	}

	newMember := pickOneRandomWithout(freeMembers, members)

	if newMember == "" {
		return nil, "", fmt.Errorf("no free members")
	}

	for index, value := range members {
		if value == old_reviewer_id {
			members[index] = newMember
			break
		}
	}

	query = `
		UPDATE pull_request_reviewers SET user_id = ($1)
		WHERE user_id = ($2);
	`

	_, err = tx.Exec(ctx, query, newMember, old_reviewer_id)
	if err != nil {
		return nil, "", fmt.Errorf("failed to update old reviewer: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, "", fmt.Errorf("commit tx: %w", err)
	}

	pr.Assigned_reviewers = members

	return pr, newMember, nil
}

func (db *DB) GetReview(ctx context.Context, user_id string) ([]types.PR_GET, error) {
	query := `
		SELECT pr_id from pull_request_reviewers
		WHERE user_id = ($1);
	`

	rows, err := db.Pool.Query(ctx, query, user_id)
	if err != nil {
		return nil, fmt.Errorf("failed to get prs: %w", err)
	}
	defer rows.Close()

	prIds := []string{}

	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			return nil, fmt.Errorf("failed to scan pr id: %w", err)
		}
		prIds = append(prIds, m)
	}

	prs := []types.PR_GET{}

	query = `
		SELECT pull_request_id, pull_request_name, author_id, status from pull_requests
		WHERE pull_request_id = ($1);
	`

	for _, value := range prIds {
		row := db.Pool.QueryRow(ctx, query, value)

		var m types.PR_GET

		if err := row.Scan(&m.PR_id, &m.PR_name, &m.Author_id, &m.Status); err != nil {
			return nil, fmt.Errorf("failed to scan pr: %w", err)
		}

		prs = append(prs, m)
	}

	return prs, nil
}

func pickOneRandomWithout(values []string, members []string) string {
	exclude := []string{}
	for _, value := range values {
		skip := false
		for _, member := range members {
			if value == member {
				skip = true
				break
			}
		}
		if !skip {
			exclude = append(exclude, value)
		}
	}

	if len(exclude) == 0 {
		return ""
	}

	i := rand.Intn(len(exclude))

	return exclude[i]
}

func pickTwoRandom(values []string) []string {
	i := rand.Intn(len(values))

	j := rand.Intn(len(values) - 1)
	if j >= i {
		j++
	}

	return []string{values[i], values[j]}
}

func makeDatabaseURL(config *config.Config) string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		config.DB.User,
		config.DB.Password,
		config.DB.Host,
		"5432",
		config.DB.Name,
		config.DB.SSLMode,
	)
}
