package user

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/hamdimuzakkiy/users-example/pkg/userspb"
)

var ErrNotFound = errors.New("user not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, name, email string) (*userspb.User, error) {
	result, err := r.db.ExecContext(ctx, `INSERT INTO users (name, email) VALUES (?, ?)`, name, email)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return r.Get(ctx, id)
}

func (r *Repository) Get(ctx context.Context, id int64) (*userspb.User, error) {
	row := r.db.QueryRowContext(ctx, `
SELECT id, name, email, created_at, updated_at
FROM users
WHERE id = ?`, id)

	user, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return user, err
}

func (r *Repository) List(ctx context.Context) ([]*userspb.User, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT id, name, email, created_at, updated_at
FROM users
ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]*userspb.User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, rows.Err()
}

func (r *Repository) Update(ctx context.Context, id int64, name, email string) (*userspb.User, error) {
	result, err := r.db.ExecContext(ctx, `
UPDATE users
SET name = ?, email = ?
WHERE id = ?`, name, email, id)
	if err != nil {
		return nil, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, ErrNotFound
	}

	return r.Get(ctx, id)
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanUser(s scanner) (*userspb.User, error) {
	var user userspb.User
	var createdAt time.Time
	var updatedAt time.Time

	if err := s.Scan(&user.Id, &user.Name, &user.Email, &createdAt, &updatedAt); err != nil {
		return nil, err
	}

	user.CreatedAt = createdAt.Format(time.RFC3339)
	user.UpdatedAt = updatedAt.Format(time.RFC3339)
	return &user, nil
}
