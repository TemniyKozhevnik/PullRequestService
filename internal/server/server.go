package server

import (
	"PR_service/internal/config"
	"PR_service/internal/types"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"PR_service/internal/database"
)

type Server struct {
	db     *database.DB
	config *config.Config
	Mux    *http.ServeMux
}

func InitServer(db *database.DB, config *config.Config) *Server {
	return (&Server{
		db:     db,
		config: config,
		Mux:    http.NewServeMux(),
	})
}

func (server *Server) routes() {
	server.Mux.HandleFunc("/team/add", server.HandleCreateTeam)
	server.Mux.HandleFunc("/team/get", server.HandleGetTeam)
	server.Mux.HandleFunc("/users/setIsActive", server.HandleSetActive)
	server.Mux.HandleFunc("/pullRequest/create", server.HandlePRCreate)
	server.Mux.HandleFunc("/pullRequest/merge", server.HandlePRMerge)
	server.Mux.HandleFunc("/pullRequest/reassign", server.HandlePRReassign)
	server.Mux.HandleFunc("/users/getReview", server.HandleGetReview)
}

func (server *Server) Start() error {
	defer server.db.Pool.Close()

	server.routes()

	slog.Info(fmt.Sprintf("Server running on %s", server.config.HTTP.Port))

	return http.ListenAndServe(":"+server.config.HTTP.Port, server.Mux)
}

func (server *Server) HandleCreateTeam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var team types.Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}

	err := server.db.CreateTeamWithMembers(r.Context(), &team)
	if err != nil {
		if err.Error() == "team_name already exists" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]string{
					"code":    "TEAM_EXISTS",
					"message": "team_name already exists",
				},
			})
			return
		}

		http.Error(w, "failed to create team: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"team_name": team.TeamName,
		"members":   team.Members,
	})
}

func (server *Server) HandleGetTeam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query()

	teamName := query.Get("team_name")

	team, err := server.db.GetTeam(r.Context(), teamName)
	if err != nil {
		if err.Error() == "team not found" {
			http.Error(w, "team not found", http.StatusNotFound)
			return
		}

		http.Error(w, "failed to get team: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"team_name": team.TeamName,
		"members":   team.Members,
	})
}

func (server *Server) HandleSetActive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var userShort types.UserShort
	if err := json.NewDecoder(r.Body).Decode(&userShort); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}

	user, err := server.db.SetActive(r.Context(), userShort.UserID, userShort.IsActive)
	if err != nil {
		if err.Error() == "user not found" {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}

		http.Error(w, "failed to set active flag: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"user": user,
	})
}

func (server *Server) HandlePRCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var pr_short types.PR
	if err := json.NewDecoder(r.Body).Decode(&pr_short); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}

	pr, err := server.db.CreatePullRequest(r.Context(), pr_short.PR_id, pr_short.PR_name, pr_short.Author_id)
	if err != nil {
		if err.Error() == "author not found" {
			http.Error(w, "author not found", http.StatusNotFound)
			return
		}

		if err.Error() == "author is not active" {
			http.Error(w, "author is not active", http.StatusBadRequest)
			return
		}

		if err.Error() == "pull request already exists" {
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]string{
					"code":    "PR_EXISTS",
					"message": "PR id already exists",
				},
			})
			return
		}

		http.Error(w, "failed to create pull request "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"pr": pr,
	})
}

func (server *Server) HandlePRMerge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var pr_id types.PR_id
	if err := json.NewDecoder(r.Body).Decode(&pr_id); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}

	pr, err := server.db.SetMerge(r.Context(), pr_id.ID)
	if err != nil {
		if err.Error() == "pr not found" {
			http.Error(w, "pr not found", http.StatusNotFound)
			return
		}

		http.Error(w, "failed to merge pull request: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"pr": pr,
	})
}

func (server *Server) HandlePRReassign(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var reassign types.Reassign
	if err := json.NewDecoder(r.Body).Decode(&reassign); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}

	pr, newMember, err := server.db.Reassign(r.Context(), reassign.PR_id, reassign.OldReviewerId)
	if err != nil {
		if err.Error() == "pr not found" {
			http.Error(w, "pr not found", http.StatusNotFound)
			return
		}

		if err.Error() == "user not found" {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}

		if err.Error() == "no free members" {
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]string{
					"code":    "NO_CANDIDATE",
					"message": "no active replacement candidate in team",
				},
			})
			return
		}

		if err.Error() == "pr is merged" {
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]string{
					"code":    "PR_MERGED",
					"message": "cannot reassign on merged PR",
				},
			})
			return
		}

		if err.Error() == "user not assigned" {
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]string{
					"code":    "NOT_ASSIGNED",
					"message": "reviewer is not assigned to this PR",
				},
			})
			return
		}

		http.Error(w, "failed to reassign pull request: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"pr":          pr,
		"replaced_by": newMember,
	})
}

func (server *Server) HandleGetReview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query()

	user_id := query.Get("user_id")

	prs, err := server.db.GetReview(r.Context(), user_id)
	if err != nil {
		http.Error(w, "failed to get pull requests: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"user_id":       user_id,
		"pull_requests": prs,
	})
}
