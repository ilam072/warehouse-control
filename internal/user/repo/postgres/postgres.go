package userrepo

import (
	"context"
	"database/sql"
	"errors"
	"github.com/ilam072/warehouse-control/internal/types/domain"
	"github.com/ilam072/warehouse-control/internal/user/repo"
	"github.com/ilam072/warehouse-control/pkg/errutils"
	"github.com/lib/pq"
	"github.com/wb-go/wbf/dbpg"

	"github.com/google/uuid"
)

type UserRepo struct {
	db *dbpg.DB
}

func New(db *dbpg.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) CreateUser(ctx context.Context, user domain.User) (uuid.UUID, error) {
	query := `
		INSERT INTO users (username, password_hash, role)
		VALUES ($1, $2, $3)
		RETURNING id;
	`

	var id uuid.UUID
	if err := r.db.QueryRowContext(ctx, query, user.Username, user.PasswordHash, user.Role).Scan(&id); err != nil {
		if isUniqueViolation(err) {
			return uuid.Nil, errutils.Wrap("failed to create user", repo.ErrUserAlreadyExists)
		}
		return uuid.Nil, errutils.Wrap("failed to create user", err)
	}

	return id, nil
}

func (r *UserRepo) GetUserByName(ctx context.Context, name string) (domain.User, error) {
	query := `
		SELECT id, username, password_hash, role, created_at
		FROM users
		WHERE username = $1;
	`

	var user domain.User
	err := r.db.QueryRowContext(ctx, query, name).
		Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, errutils.Wrap("failed to get user", repo.ErrUserNotFound)
		}
		return domain.User{}, errutils.Wrap("failed to get user", err)
	}

	return user, nil
}

func (r *UserRepo) GetUserByID(ctx context.Context, ID uuid.UUID) (domain.User, error) {
	query := `
		SELECT id, username, password_hash, role, created_at
		FROM users
		WHERE id = $1;
	`

	var user domain.User
	err := r.db.QueryRowContext(ctx, query, ID).
		Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, errutils.Wrap("failed to get user", repo.ErrUserNotFound)
		}
		return domain.User{}, errutils.Wrap("failed to get user", err)
	}

	return user, nil
}

func (r *UserRepo) UpdateRole(ctx context.Context, id uuid.UUID, role domain.UserRole) error {
	query := `UPDATE users SET role = $1 WHERE id = $2`

	res, err := r.db.ExecContext(ctx, query, role, id)
	if err != nil {
		return errutils.Wrap("failed to update user role", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return errutils.Wrap("failed to get affected rows number", err)
	}

	if rows == 0 {
		return repo.ErrUserNotFound
	}

	return nil
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}
