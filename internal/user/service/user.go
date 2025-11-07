package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/ilam072/warehouse-control/internal/types/domain"
	"github.com/ilam072/warehouse-control/internal/types/dto"
	"github.com/ilam072/warehouse-control/internal/user/repo"
	"github.com/ilam072/warehouse-control/pkg/errutils"
	"golang.org/x/crypto/bcrypt"
)

type UserRepo interface {
	CreateUser(ctx context.Context, user domain.User) (uuid.UUID, error)
	GetUserByName(ctx context.Context, username string) (domain.User, error)
	UpdateRole(ctx context.Context, id uuid.UUID, role domain.UserRole) error
}

type TokenManager interface {
	NewToken(userID, role string, ttl time.Duration) (string, error)
}

type User struct {
	repo     UserRepo
	manager  TokenManager
	tokenTTL time.Duration
}

func NewUser(repo UserRepo, manager TokenManager, tokenTTL time.Duration) *User {
	return &User{
		repo:     repo,
		manager:  manager,
		tokenTTL: tokenTTL,
	}
}

// Register создает нового пользователя с ролью по умолчанию "viewer"
func (u *User) Register(ctx context.Context, input dto.RegisterUser) (string, error) {
	const op = "service.user.Register"

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", errutils.Wrap(op, err)
	}

	domainUser := domain.User{
		Username:     input.Username,
		PasswordHash: string(passwordHash),
		Role:         domain.RoleViewer, // роль по умолчанию
	}

	ID, err := u.repo.CreateUser(ctx, domainUser)
	if err != nil {
		if errors.Is(err, repo.ErrUserAlreadyExists) {
			return "", errutils.Wrap(op, domain.ErrUserAlreadyExists)
		}
		return "", errutils.Wrap(op, err)
	}

	return ID.String(), nil
}

// Login проверяет учетные данные и возвращает JWT токен
func (u *User) Login(ctx context.Context, creds dto.LoginUser) (string, error) {
	const op = "service.user.Login"

	user, err := u.repo.GetUserByName(ctx, creds.Username)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return "", errutils.Wrap(op, domain.ErrInvalidCredentials)
		}
		return "", errutils.Wrap(op, err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(creds.Password)); err != nil {
		return "", errutils.Wrap(op, domain.ErrInvalidCredentials)
	}

	token, err := u.manager.NewToken(user.ID.String(), string(user.Role), u.tokenTTL)
	if err != nil {
		return "", errutils.Wrap(op, err)
	}

	return token, nil
}

func (u *User) UpdateRole(ctx context.Context, id uuid.UUID, role dto.UpdateUserRole) error {
	const op = "service.user.UpdateRole"

	if err := u.repo.UpdateRole(ctx, id, domain.UserRole(role.Role)); err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return errutils.Wrap(op, domain.ErrUserNotFound)
		}
		return errutils.Wrap(op, err)
	}

	return nil
}
