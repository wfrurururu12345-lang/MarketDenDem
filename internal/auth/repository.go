package auth

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Username     *string   `json:"username"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(
	ctx context.Context,
	email string,
	username *string,
	passwordHash string,
) (User, error) {

	var user User

	err := r.db.QueryRow(ctx, `
		INSERT INTO users (email, username, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id::text, email, username, created_at
	`, email, username, passwordHash).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.CreatedAt,
	)

	return user, err
}

func (r *Repository) FindByEmail(
	ctx context.Context,
	email string,
) (User, error) {

	var user User

	err := r.db.QueryRow(ctx, `
		SELECT id::text, email, username,
		       password_hash, created_at
		FROM users
		WHERE email = $1
	`, email).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	return user, err
}

func (r *Repository) FindByID(
	ctx context.Context,
	id string,
) (User, error) {

	var user User

	err := r.db.QueryRow(ctx, `
		SELECT id::text, email, username, created_at
		FROM users
		WHERE id = $1::uuid
	`, id).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.CreatedAt,
	)

	return user, err
}
