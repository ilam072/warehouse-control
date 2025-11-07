package service

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/ilam072/warehouse-control/internal/item/repo"
	"github.com/ilam072/warehouse-control/internal/types/domain"
	"github.com/ilam072/warehouse-control/internal/types/dto"
	"github.com/ilam072/warehouse-control/pkg/errutils"
	"time"
)

type ItemRepo interface {
	CreateItem(ctx context.Context, item domain.Item, actorID uuid.UUID, actorRole domain.UserRole) (uuid.UUID, error)
	GetItemByID(ctx context.Context, id uuid.UUID) (domain.Item, error)
	GetAllItems(ctx context.Context, search *string) ([]domain.Item, error)
	UpdateItem(ctx context.Context, item domain.Item, actorID uuid.UUID, actorRole domain.UserRole) error
	DeleteItem(ctx context.Context, id, actorID uuid.UUID, actorRole domain.UserRole) error
	GetItemHistory(ctx context.Context, itemID uuid.UUID, from, to *time.Time, userID *uuid.UUID, action *string) ([]domain.ItemHistory, error)
}

type Item struct {
	repo ItemRepo
}

func (i *Item) CreateItem(ctx context.Context, item dto.CreateItem, userID uuid.UUID, actorRole string) (uuid.UUID, error) {
	const op = "service.item.Create"

	domainItem := domain.Item{
		Sku:         item.Sku,
		Title:       item.Title,
		Description: item.Description,
		Quantity:    item.Quantity,
		CreatedBy:   userID,
	}

	ID, err := i.repo.CreateItem(ctx, domainItem, userID, domain.UserRole(actorRole))
	if err != nil {
		if errors.Is(err, repo.ErrItemExists) {
			return uuid.Nil, errutils.Wrap(op, domain.ErrItemExists)
		}
		return uuid.Nil, errutils.Wrap(op, err)
	}

	return ID, nil
}

func (i *Item) GetItemByID(ctx context.Context, id uuid.UUID) (dto.GetItem, error) {
	const op = "service.item.GetByID"

	item, err := i.repo.GetItemByID(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrItemNotFound) {
			return dto.GetItem{}, errutils.Wrap(op, domain.ErrItemNotFound)
		}
		return dto.GetItem{}, errutils.Wrap(op, err)
	}

	dtoItem := dto.GetItem{
		ID:          item.ID,
		Sku:         item.Sku,
		Title:       item.Title,
		Description: item.Description,
		Quantity:    item.Quantity,
	}

	return dtoItem, nil
}

func (i *Item) GetAllItems(ctx context.Context, search *string) (dto.Items, error) {
	const op = "service.item.GetAll"

	items, err := i.repo.GetAllItems(ctx, search)
	if err != nil {
		return dto.Items{}, errutils.Wrap(op, err)
	}

	if len(items) == 0 {
		return dto.Items{Items: []dto.GetItem{}}, nil
	}

	var dtoItems []dto.GetItem
	for _, item := range items {
		dtoItems = append(dtoItems, dto.GetItem{
			ID:          item.ID,
			Sku:         item.Sku,
			Title:       item.Title,
			Description: item.Description,
			Quantity:    item.Quantity,
		})
	}

	return dto.Items{Items: dtoItems}, nil
}

func (i *Item) UpdateItem(ctx context.Context, id uuid.UUID, item dto.UpdateItem, userID uuid.UUID, actorRole string) error {
	const op = "service.item.Update"

	domainItem := domain.Item{
		ID:          id,
		Sku:         item.Sku,
		Title:       item.Title,
		Description: item.Description,
		Quantity:    item.Quantity,
	}

	err := i.repo.UpdateItem(ctx, domainItem, userID, domain.UserRole(actorRole))
	if err != nil {
		if errors.Is(err, repo.ErrItemNotFound) {
			return errutils.Wrap(op, domain.ErrItemNotFound)
		}
		return errutils.Wrap(op, err)
	}

	return nil
}

func (i *Item) DeleteItem(ctx context.Context, id, userID uuid.UUID, actorRole string) error {
	const op = "service.item.Delete"

	err := i.repo.DeleteItem(ctx, id, userID, domain.UserRole(actorRole))
	if err != nil {
		if errors.Is(err, repo.ErrItemNotFound) {
			return errutils.Wrap(op, domain.ErrItemNotFound)
		}
		return errutils.Wrap(op, err)
	}

	return nil
}

func (i *Item) GetItemHistory(
	ctx context.Context,
	itemID uuid.UUID,
	from, to *time.Time,
	userID *uuid.UUID,
	action *string,
) (dto.ItemHistoryList, error) {
	const op = "service.item.GetItemHistory"

	history, err := i.repo.GetItemHistory(ctx, itemID, from, to, userID, action)
	if err != nil {
		return dto.ItemHistoryList{}, errutils.Wrap(op, err)
	}

	var dtoList dto.ItemHistoryList
	for _, h := range history {
		dtoList.History = append(dtoList.History, dto.GetItemHistory{
			ID:         h.ID,
			ItemID:     h.ItemID,
			Action:     string(h.Action),
			ActorID:    h.ActorID,
			ActorRole:  h.ActorRole,
			RecordedAt: h.RecordedAt,
			OldData:    h.OldData,
			NewData:    h.NewData,
		})
	}

	return dtoList, nil
}
