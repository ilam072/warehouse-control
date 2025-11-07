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
	"strconv"
	"time"
)

type Item interface {
	CreateItem(ctx context.Context, item dto.CreateItem, userID uuid.UUID, actorRole string) (uuid.UUID, error)
	GetItemByID(ctx context.Context, id uuid.UUID) (dto.GetItem, error)
	GetAllItems(ctx context.Context, search *string) (dto.Items, error)
	UpdateItem(ctx context.Context, id uuid.UUID, item dto.UpdateItem, userID uuid.UUID, actorRole string) error
	DeleteItem(ctx context.Context, id, userID uuid.UUID, actorRole string) error
	GetItemHistory(ctx context.Context, itemID uuid.UUID, from, to *time.Time, userID *uuid.UUID, action *string) (dto.ItemHistoryList, error)
	GetDiff(ctx context.Context, itemID uuid.UUID, id1, id2 int) (dto.ItemDiff, error)
}

type Validator interface {
	Validate(i interface{}) error
}

type ItemHandler struct {
	item      Item
	validator Validator
}

func NewItemHandler(item Item, validator Validator) *ItemHandler {
	return &ItemHandler{item: item, validator: validator}
}

// POST /api/item
func (h *ItemHandler) CreateItem(c *ginext.Context) {
	var item dto.CreateItem
	if err := c.BindJSON(&item); err != nil {
		zlog.Logger.Error().Err(err).Msg("failed to bind item JSON")
		response.Error("invalid request body").WriteJSON(c, http.StatusBadRequest)
		return
	}

	if err := h.validator.Validate(item); err != nil {
		zlog.Logger.Error().Err(err).Msg("validation error")
		response.Error(fmt.Sprintf("validation error: %s", err.Error())).WriteJSON(c, http.StatusBadRequest)
		return
	}

	userID, role, ok := h.getUserData(c)
	if !ok {
		return
	}

	ID, err := h.item.CreateItem(c.Request.Context(), item, userID, role)
	if err != nil {
		if errors.Is(err, domain.ErrItemExists) {
			zlog.Logger.Error().Err(err).Msg("failed to create item: item with such sku exists")
			response.Error("item with such sku exists").WriteJSON(c, http.StatusConflict)
			return
		}
		zlog.Logger.Error().Err(err).Any("item", item).Msg("failed to create item")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusCreated, ginext.H{"item_id": ID})
}

// GET /api/item/:id
func (h *ItemHandler) GetItemByID(c *ginext.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		zlog.Logger.Error().Err(err).Any("id", c.Param("id")).Msg("invalid item id param")
		response.Error("invalid item id: must be uuid").WriteJSON(c, http.StatusBadRequest)
		return
	}

	item, err := h.item.GetItemByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrItemNotFound) {
			zlog.Logger.Error().Err(err).Msg("item not found")
			response.Error("item not found").WriteJSON(c, http.StatusNotFound)
			return
		}
		zlog.Logger.Error().Err(err).Str("item_id", id.String()).Msg("failed to get item by id")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusOK, ginext.H{"item": item})
}

// GET /api/items?search=...
func (h *ItemHandler) GetAllItems(c *ginext.Context) {
	search := c.Query("search")

	items, err := h.item.GetAllItems(c.Request.Context(), &search)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("failed to get all items")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusOK, items)
}

// PUT /api/item/:id
func (h *ItemHandler) UpdateItem(c *ginext.Context) {
	userID, role, ok := h.getUserData(c)
	if !ok {
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		zlog.Logger.Error().Err(err).Any("id", c.Param("id")).Msg("invalid item id param")
		response.Error("invalid item id: must be uuid").WriteJSON(c, http.StatusBadRequest)
		return
	}

	var item dto.UpdateItem
	if err := c.BindJSON(&item); err != nil {
		zlog.Logger.Error().Err(err).Msg("failed to bind item JSON")
		response.Error("invalid request body").WriteJSON(c, http.StatusBadRequest)
		return
	}

	if err := h.validator.Validate(item); err != nil {
		zlog.Logger.Error().Err(err).Msg("validation error")
		response.Error(fmt.Sprintf("validation error: %s", err.Error())).WriteJSON(c, http.StatusBadRequest)
		return
	}

	if err = h.item.UpdateItem(c.Request.Context(), id, item, userID, role); err != nil {
		if errors.Is(err, domain.ErrItemNotFound) {
			response.Error("item not found").WriteJSON(c, http.StatusNotFound)
			return
		}
		zlog.Logger.Error().Err(err).Msg("failed to update item")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusOK, ginext.H{"message": "item successfully updated"})
}

// DELETE /api/item/:id
func (h *ItemHandler) DeleteItem(c *ginext.Context) {
	userID, role, ok := h.getUserData(c)
	if !ok {
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		zlog.Logger.Error().Err(err).Any("id", c.Param("id")).Msg("invalid item id param")
		response.Error("invalid item id: must be uuid").WriteJSON(c, http.StatusBadRequest)
		return
	}

	err = h.item.DeleteItem(c.Request.Context(), id, userID, role)
	if err != nil {
		if errors.Is(err, domain.ErrItemNotFound) {
			response.Error("item not found").WriteJSON(c, http.StatusNotFound)
			return
		}
		zlog.Logger.Error().Err(err).Msg("failed to delete item")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusOK, ginext.H{"message": "item successfully deleted"})
}

// GET /api/item/:id/history?from=2025-11-01&to=2025-11-06&user_id=...&action=UPDATE
func (h *ItemHandler) GetItemHistory(c *ginext.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error("invalid 'item id': must be UUID format").WriteJSON(c, http.StatusBadRequest)
		return
	}

	var from, to *time.Time

	if v := c.Query("from"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			zlog.Logger.Error().Err(err).Str("from", v).Msg("invalid from date format")
			response.Error("invalid 'from' param: must be RFC3339 (e.g. 2025-11-06T15:04:05Z)").WriteJSON(c, http.StatusBadRequest)
			return
		}
		from = &t
	}

	if v := c.Query("to"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			zlog.Logger.Error().Err(err).Str("to", v).Msg("invalid to date format")
			response.Error("invalid 'to' param: must be RFC3339 (e.g. 2025-11-06T15:04:05Z)").WriteJSON(c, http.StatusBadRequest)
			return
		}
		to = &t
	}

	var userID *uuid.UUID
	if v := c.Query("user_id"); v != "" {
		uid, err := uuid.Parse(v)
		if err != nil {
			zlog.Logger.Error().Err(err).Str("user_id", v).Msg("invalid user_id format")
			response.Error("invalid 'user_id': must be UUID format").WriteJSON(c, http.StatusBadRequest)
			return
		}
		userID = &uid
	}

	action := c.Query("action")

	history, err := h.item.GetItemHistory(c.Request.Context(), id, from, to, userID, &action)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("failed to get item history")
		response.Error("internal server error").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusOK, history)
}

// GET /api/item/:id/diff?history_id1=123&history_id2=124
func (h *ItemHandler) GetDiff(c *ginext.Context) {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error("invalid 'item id': must be UUID format").WriteJSON(c, http.StatusBadRequest)
		return
	}

	h1Str := c.Query("history_id1")
	h2Str := c.Query("history_id2")

	if h1Str == "" || h2Str == "" {
		response.Error("history_id1 and history_id2 are required").WriteJSON(c, http.StatusBadRequest)
		return
	}

	h1, err1 := strconv.Atoi(h1Str)
	h2, err2 := strconv.Atoi(h2Str)
	if err1 != nil || err2 != nil {
		response.Error("invalid history_id format (must be int)").WriteJSON(c, http.StatusBadRequest)
		return
	}

	diff, err := h.item.GetDiff(c.Request.Context(), itemID, h1, h2)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("failed to get diff between item histories")
		response.Error("failed to get diff").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusOK, ginext.H{"diff": diff})
}

func (h *ItemHandler) getUserData(c *ginext.Context) (uuid.UUID, string, bool) {
	userID, ok := c.Get("user_id")
	if !ok {
		response.Error("missing user_id in token").WriteJSON(c, http.StatusUnauthorized)
		return uuid.Nil, "", false
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		zlog.Logger.Warn().
			Interface("user_id", userID).
			Msg("failed to parse user id to uuid")

		response.Error("user_id must be uuid format").WriteJSON(c, http.StatusUnauthorized)
		return uuid.Nil, "", false
	}

	role, ok := c.Get("role")
	if !ok {
		response.Error("missing role in token").WriteJSON(c, http.StatusUnauthorized)
		return uuid.Nil, "", false
	}

	roleStr, ok := role.(string)
	if !ok {
		zlog.Logger.Warn().
			Interface("role", role).
			Msg("invalid role type in context")

		response.Error("invalid role type").WriteJSON(c, http.StatusUnauthorized)
		return uuid.Nil, "", false
	}

	return userUUID, roleStr, true
}
