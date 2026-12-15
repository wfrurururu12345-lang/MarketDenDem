package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"marketplace/internal/auth"
	"marketplace/internal/middleware"
)

type AuthHandler struct {
	users     *auth.Repository
	tokens    *auth.TokenManager
	dummyHash string
}

type credentials struct {
	Email    string  `json:"email"`
	Password string  `json:"password"`
	Username *string `json:"username"`
}

func NewAuthHandler(
	users *auth.Repository,
	tokens *auth.TokenManager,
) (*AuthHandler, error) {

	dummyHash, err := auth.HashPassword("dummy-password-not-an-account")
	if err != nil {
		return nil, err
	}

	return &AuthHandler{
		users:     users,
		tokens:    tokens,
		dummyHash: dummyHash,
	}, nil
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]interface{}{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}

func decodeCredentials(
	w http.ResponseWriter,
	r *http.Request,
) (credentials, bool) {

	var input credentials

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		writeError(w, 400, "INVALID_JSON", "Некорректный запрос")
		return input, false
	}

	if err := decoder.Decode(new(interface{})); err != io.EOF {
		writeError(w, 400, "INVALID_JSON", "Ошибка JSON")
		return input, false
	}

	input.Email = strings.ToLower(
		strings.TrimSpace(input.Email),
	)

	return input, true
}

func (h *AuthHandler) Register(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, ok := decodeCredentials(w, r)
	if !ok {
		return
	}

	address, err := mail.ParseAddress(input.Email)

	if err != nil ||
		address.Address != input.Email ||
		len(input.Email) > 254 {

		writeError(w, 400, "INVALID_EMAIL", "Некорректная почта")
		return
	}

	if len(input.Password) < 8 || len(input.Password) > 128 {
		writeError(w, 400, "INVALID_PASSWORD",
			"Пароль: 8–128 байт")
		return
	}

	if input.Username != nil {
		name := strings.TrimSpace(*input.Username)
		length := utf8.RuneCountInString(name)

		if length < 2 || length > 50 {
			writeError(w, 400, "INVALID_USERNAME",
				"Имя: 2–50 символов")
			return
		}

		input.Username = &name
	}

	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		writeError(w, 500, "INTERNAL_ERROR", "Ошибка регистрации")
		return
	}

	user, err := h.users.Create(
		r.Context(),
		input.Email,
		input.Username,
		hash,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeError(w, 409, "EMAIL_EXISTS",
				"Почта уже занята")
			return
		}

		writeError(w, 500, "INTERNAL_ERROR", "Ошибка регистрации")
		return
	}

	writeJSON(w, 201, user)
}

func (h *AuthHandler) Login(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, ok := decodeCredentials(w, r)
	if !ok {
		return
	}

	user, err := h.users.FindByEmail(
		r.Context(),
		input.Email,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		auth.VerifyPassword(input.Password, h.dummyHash)

		writeError(w, 401, "INVALID_CREDENTIALS",
			"Неверный логин или пароль")
		return
	}

	if err != nil {
		writeError(w, 500, "INTERNAL_ERROR", "Ошибка входа")
		return
	}

	if !auth.VerifyPassword(input.Password, user.PasswordHash) {
		writeError(w, 401, "INVALID_CREDENTIALS",
			"Неверный логин или пароль")
		return
	}

	token, err := h.tokens.Issue(user.ID)
	if err != nil {
		writeError(w, 500, "INTERNAL_ERROR", "Ошибка создания токена")
		return
	}

	w.Header().Set("Cache-Control", "no-store")

	writeJSON(w, 200, map[string]interface{}{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   int(auth.TokenLifetime.Seconds()),
	})
}

func (h *AuthHandler) Me(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := middleware.UserID(r.Context())

	user, err := h.users.FindByID(r.Context(), id)

	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, 401, "ACCOUNT_NOT_FOUND",
			"Аккаунт недоступен")
		return
	}

	if err != nil {
		writeError(w, 500, "INTERNAL_ERROR", "Ошибка получения аккаунта")
		return
	}

	writeJSON(w, 200, user)
}
