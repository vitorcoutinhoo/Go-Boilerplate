package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/yourusername/go-rest-boilerplate/internal/user"
	"github.com/yourusername/go-rest-boilerplate/pkg/response"
	"github.com/yourusername/go-rest-boilerplate/pkg/validate"
	"golang.org/x/crypto/bcrypt"
)

// -------------------------------------------------------------------
// Service
// -------------------------------------------------------------------

type Service struct {
	users     *user.Service
	jwtSecret string
}

func NewService(users *user.Service, jwtSecret string) *Service {
	return &Service{users: users, jwtSecret: jwtSecret}
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// Register creates a new user after hashing their password.
func (s *Service) Register(name, email, password string) (*user.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return s.users.Create(name, email, string(hash))
}

// Login validates credentials and returns a token pair.
func (s *Service) Login(email, password string) (*TokenPair, error) {
	u, err := s.users.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return nil, err
	}
	return s.generateTokenPair(u.ID)
}

// RefreshToken validates a refresh token and issues a new pair.
func (s *Service) RefreshToken(refreshToken string) (*TokenPair, error) {
	claims, err := s.parseToken(refreshToken)
	if err != nil {
		return nil, err
	}
	sub, ok := claims["sub"].(string)
	if !ok || sub == "" {
		return nil, errors.New("invalid token claims")
	}
	return s.generateTokenPair(sub)
}

func (s *Service) generateTokenPair(userID string) (*TokenPair, error) {
	access, err := s.newToken(userID, 15*time.Minute)
	if err != nil {
		return nil, err
	}
	refresh, err := s.newToken(userID, 7*24*time.Hour)
	if err != nil {
		return nil, err
	}
	return &TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *Service) newToken(userID string, ttl time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(ttl).Unix(),
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *Service) parseToken(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}
	return claims, nil
}

// -------------------------------------------------------------------
// Handler
// -------------------------------------------------------------------

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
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
	if !validate.MinLen(req.Password, 8) {
		response.Error(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}
	if !validate.MaxLen(req.Password, 72) {
		response.Error(w, http.StatusBadRequest, "password must be at most 72 characters")
		return
	}
	u, err := h.svc.Register(req.Name, req.Email, req.Password)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not create user")
		return
	}
	response.JSON(w, http.StatusCreated, u)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	if !validate.Email(req.Email) || !validate.NotEmpty(req.Password) {
		response.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	tokens, err := h.svc.Login(req.Email, req.Password)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	response.JSON(w, http.StatusOK, tokens)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	if !validate.NotEmpty(req.RefreshToken) {
		response.Error(w, http.StatusBadRequest, "refresh_token is required")
		return
	}
	tokens, err := h.svc.RefreshToken(req.RefreshToken)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}
	response.JSON(w, http.StatusOK, tokens)
}
