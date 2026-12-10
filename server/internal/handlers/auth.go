package handlers

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	mysql "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	DB *sql.DB
}

type registerRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authenticatedUser struct {
	ID       int64
	FullName string
	Email    string
	Phone    sql.NullString
	Role     string
	Status   string
}

type authSession struct {
	User      authenticatedUser
	SessionID int64
}

type sessionContextKey struct{}

var (
	emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	phonePattern = regexp.MustCompile(`^[0-9+() .-]{7,30}$`)
)

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		return err
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("request must contain exactly one JSON object")
	}

	return nil
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var input registerRequest
	if err := decodeJSON(w, r, &input); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"error":   "invalid registration data",
		})
		return
	}

	name := strings.TrimSpace(input.FullName)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	phone := strings.TrimSpace(input.Phone)
	role := strings.ToLower(strings.TrimSpace(input.Role))

	if utf8.RuneCountInString(name) < 2 ||
		utf8.RuneCountInString(name) > 150 {
		respondJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"error":   "full_name must contain 2 to 150 characters",
		})
		return
	}

	if len(email) > 190 || !emailPattern.MatchString(email) {
		respondJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"error":   "a valid email address is required",
		})
		return
	}

	if phone != "" && !phonePattern.MatchString(phone) {
		respondJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"error":   "invalid phone number",
		})
		return
	}

	if len(input.Password) < 8 || len(input.Password) > 72 {
		respondJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"error":   "password must contain 8 to 72 bytes",
		})
		return
	}

	if role == "" {
		role = "tenant"
	}

	if role != "tenant" && role != "landlord" && role != "agent" {
		respondJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"error":   "role must be tenant, landlord or agent",
		})
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "could not process registration",
		})
		return
	}

	result, err := h.DB.ExecContext(
		r.Context(),
		`INSERT INTO users (full_name, email, phone, password_hash, role)
		 VALUES (?, ?, NULLIF(?, ''), ?, ?)`,
		name, email, phone, string(passwordHash), role,
	)
	if err != nil {
		if isDuplicateEntry(err) {
			respondJSON(w, http.StatusConflict, map[string]any{
				"success": false,
				"error":   "email or phone number is already registered",
			})
			return
		}

		respondJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "registration could not be completed",
		})
		return
	}

	userID, err := result.LastInsertId()
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "account created but could not retrieve account ID",
		})
		return
	}

	respondJSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"message": "account registered successfully",
		"user": map[string]any{
			"id":        userID,
			"full_name": name,
			"email":     email,
			"phone":     phone,
			"role":      role,
			"status":    "active",
		},
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var input loginRequest
	if err := decodeJSON(w, r, &input); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"error":   "invalid login data",
		})
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

	if len(email) > 190 || !emailPattern.MatchString(email) ||
		len(input.Password) == 0 || len(input.Password) > 72 {
		respondJSON(w, http.StatusUnauthorized, map[string]any{
			"success": false,
			"error":   "invalid email or password",
		})
		return
	}

	var user authenticatedUser
	var passwordHash string

	err := h.DB.QueryRowContext(
		r.Context(),
		`SELECT id, full_name, email, phone, password_hash, role, status
		 FROM users
		 WHERE email = ?
		 LIMIT 1`,
		email,
	).Scan(
		&user.ID,
		&user.FullName,
		&user.Email,
		&user.Phone,
		&passwordHash,
		&user.Role,
		&user.Status,
	)

	if err != nil || user.Status != "active" ||
		bcrypt.CompareHashAndPassword(
			[]byte(passwordHash),
			[]byte(input.Password),
		) != nil {
		respondJSON(w, http.StatusUnauthorized, map[string]any{
			"success": false,
			"error":   "invalid email or password",
		})
		return
	}

	randomToken := make([]byte, 32)
	if _, err := rand.Read(randomToken); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "could not create login session",
		})
		return
	}

	token := base64.RawURLEncoding.EncodeToString(randomToken)
	tokenHash := sha256.Sum256([]byte(token))
	expiresAt := time.Now().UTC().Add(30 * 24 * time.Hour)

	_, err = h.DB.ExecContext(
		r.Context(),
		`INSERT INTO auth_sessions (user_id, token_hash, expires_at)
		 VALUES (?, ?, ?)`,
		user.ID,
		tokenHash[:],
		expiresAt,
	)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "could not create login session",
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"success":    true,
		"message":    "login successful",
		"token":      token,
		"token_type": "Bearer",
		"expires_at": expiresAt,
		"user":       publicUser(user),
	})
}

func publicUser(user authenticatedUser) map[string]any {
	var phone any
	if user.Phone.Valid {
		phone = user.Phone.String
	}

	return map[string]any{
		"id":        user.ID,
		"full_name": user.FullName,
		"email":     user.Email,
		"phone":     phone,
		"role":      user.Role,
		"status":    user.Status,
	}
}

func (h *AuthHandler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			respondJSON(w, http.StatusUnauthorized, map[string]any{
				"success": false,
				"error":   "authentication required",
			})
			return
		}

		tokenHash := sha256.Sum256([]byte(parts[1]))

		var session authSession
		err := h.DB.QueryRowContext(
			r.Context(),
			`SELECT s.id, u.id, u.full_name, u.email, u.phone, u.role, u.status
			 FROM auth_sessions s
			 JOIN users u ON u.id = s.user_id
			 WHERE s.token_hash = ?
			   AND s.revoked_at IS NULL
			   AND s.expires_at > UTC_TIMESTAMP()
			   AND u.status = 'active'
			 LIMIT 1`,
			tokenHash[:],
		).Scan(
			&session.SessionID,
			&session.User.ID,
			&session.User.FullName,
			&session.User.Email,
			&session.User.Phone,
			&session.User.Role,
			&session.User.Status,
		)

		if err != nil {
			respondJSON(w, http.StatusUnauthorized, map[string]any{
				"success": false,
				"error":   "invalid or expired session",
			})
			return
		}

		ctx := context.WithValue(r.Context(), sessionContextKey{}, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	session, ok := r.Context().Value(sessionContextKey{}).(authSession)
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]any{
			"success": false,
			"error":   "authentication required",
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"user":    publicUser(session.User),
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	session, ok := r.Context().Value(sessionContextKey{}).(authSession)
	if !ok {
		respondJSON(w, http.StatusUnauthorized, map[string]any{
			"success": false,
			"error":   "authentication required",
		})
		return
	}

	_, err := h.DB.ExecContext(
		r.Context(),
		`UPDATE auth_sessions
		 SET revoked_at = UTC_TIMESTAMP()
		 WHERE id = ? AND revoked_at IS NULL`,
		session.SessionID,
	)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "could not end session",
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "logout successful",
	})
}

func isDuplicateEntry(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
