package user

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/go-rest-boilerplate/internal/middleware"
	"github.com/yourusername/go-rest-boilerplate/pkg/response"
	"github.com/yourusername/go-rest-boilerplate/pkg/validate"
)

// -------------------------------------------------------------------
// Model
// -------------------------------------------------------------------

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"` // never exposed in JSON
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// -------------------------------------------------------------------
// Repository
// -------------------------------------------------------------------

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) Create(name, email, hashedPassword string) (*User, error) {
	u := &User{}
	err := r.db.QueryRow(context.Background(),
		`INSERT INTO users (name, email, password)
		 VALUES ($1, $2, $3)
		 RETURNING id, name, email, created_at, updated_at`,
		name, email, hashedPassword,
	).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

func (r *Repository) FindByID(id string) (*User, error) {
	u := &User{}
	err := r.db.QueryRow(context.Background(),
		`SELECT id, name, email, password, created_at, updated_at FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

func (r *Repository) FindByEmail(email string) (*User, error) {
	u := &User{}
	err := r.db.QueryRow(context.Background(),
		`SELECT id, name, email, password, created_at, updated_at FROM users WHERE email = $1`, email,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

func (r *Repository) Update(id, name, email string) (*User, error) {
	u := &User{}
	err := r.db.QueryRow(context.Background(),
		`UPDATE users SET name = $1, email = $2, updated_at = NOW()
		 WHERE id = $3
		 RETURNING id, name, email, created_at, updated_at`,
		name, email, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

func (r *Repository) Delete(id string) error {
	_, err := r.db.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, id)
	return err
}

// -------------------------------------------------------------------
// Service
// -------------------------------------------------------------------

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(name, email, hashedPassword string) (*User, error) {
	return s.repo.Create(name, email, hashedPassword)
}

func (s *Service) FindByEmail(email string) (*User, error) {
	return s.repo.FindByEmail(email)
}

func (s *Service) FindByID(id string) (*User, error) {
	return s.repo.FindByID(id)
}

func (s *Service) Update(id, name, email string) (*User, error) {
	return s.repo.Update(id, name, email)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}

// -------------------------------------------------------------------
// Handler
// -------------------------------------------------------------------

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Me returns the authenticated user's profile.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	u, err := h.svc.FindByID(userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}
	response.JSON(w, http.StatusOK, u)
}

type updateRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req updateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	if !validate.NotEmpty(req.Name) {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}
	if !validate.Email(req.Email) {
		response.Error(w, http.StatusBadRequest, "invalid email address")
		return
	}
	u, err := h.svc.Update(userID, req.Name, req.Email)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not update user")
		return
	}
	response.JSON(w, http.StatusOK, u)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := h.svc.Delete(userID); err != nil {
		response.Error(w, http.StatusInternalServerError, "could not delete user")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "account deleted"})
}
