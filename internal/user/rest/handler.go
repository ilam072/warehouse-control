package rest

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/ilam072/warehouse-control/internal/response"
	"github.com/ilam072/warehouse-control/internal/types/domain"
	"github.com/ilam072/warehouse-control/internal/types/dto"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
	"net/http"
)

type User interface {
	Register(ctx context.Context, user dto.RegisterUser) (string, error)
	Login(ctx context.Context, creds dto.LoginUser) (string, error)
	UpdateRole(ctx context.Context, id uuid.UUID, role dto.UpdateUserRole) error
}

type Validator interface {
	Validate(i interface{}) error
}

type UserHandler struct {
	user      User
	validator Validator
}

func NewUserHandler(user User, validator Validator) *UserHandler {
	return &UserHandler{user: user, validator: validator}
}

func (h *UserHandler) SignUp(c *ginext.Context) {
	var user dto.RegisterUser
	if err := c.BindJSON(&user); err != nil {
		response.Error("invalid request body").WriteJSON(c, http.StatusBadRequest)
		return
	}

	if err := h.validator.Validate(user); err != nil {
		response.Error(fmt.Sprintf("validation error: %s", err.Error())).WriteJSON(c, http.StatusBadRequest)
		return
	}

	ID, err := h.user.Register(c.Request.Context(), user)
	if err != nil {
		if errors.Is(err, domain.ErrUserAlreadyExists) {
			response.Error("user with such name already exists").WriteJSON(c, http.StatusConflict)
			return
		}
		zlog.Logger.Error().Err(err).Str("username", user.Username).Msg("failed to register user")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusCreated, ginext.H{"user_id": ID})
}

func (h *UserHandler) SignIn(c *ginext.Context) {
	var user dto.LoginUser
	if err := c.BindJSON(&user); err != nil {
		response.Error("invalid request body").WriteJSON(c, http.StatusBadRequest)
		return
	}

	if err := h.validator.Validate(user); err != nil {
		response.Error(fmt.Sprintf("validation error: %s", err.Error())).WriteJSON(c, http.StatusBadRequest)
		return
	}

	token, err := h.user.Login(c.Request.Context(), user)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			response.Error("invalid username or password").WriteJSON(c, http.StatusUnauthorized)
			return
		}
		zlog.Logger.Error().Err(err).Str("username", user.Username).Msg("failed to login user")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusOK, ginext.H{"token": token})
}

// PATCH /users/:id/role
func (h *UserHandler) UpdateRole(c *ginext.Context) {
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		zlog.Logger.Warn().Interface("user_id", userID).Msg("failed to parse user id to uuid")
		response.Error("user_id must be uuid format").WriteJSON(c, http.StatusUnauthorized)
		return
	}

	var userRole dto.UpdateUserRole
	if err := c.BindJSON(&userRole); err != nil {
		response.Error("invalid request body").WriteJSON(c, http.StatusBadRequest)
		return
	}

	if err := h.validator.Validate(userRole); err != nil {
		response.Error(fmt.Sprintf("validation error: %s", err.Error())).WriteJSON(c, http.StatusBadRequest)
		return
	}

	if err := h.user.UpdateRole(c.Request.Context(), userID, userRole); err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			response.Error("user with such id not found").WriteJSON(c, http.StatusNotFound)
			return
		}
		zlog.Logger.Error().
			Err(err).
			Str("user_id", userID.String()).
			Any("role", userRole).Msg("failed to update user role")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Success("user role updated successfully")
}
