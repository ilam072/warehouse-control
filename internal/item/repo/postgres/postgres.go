package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/lib/pq"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ilam072/warehouse-control/internal/item/repo"
	"github.com/ilam072/warehouse-control/internal/types/domain"
	"github.com/ilam072/warehouse-control/pkg/errutils"
	"github.com/wb-go/wbf/dbpg"
)

type ItemRepo struct {
	db *dbpg.DB
}

func New(db *dbpg.DB) *ItemRepo {
	return &ItemRepo{db: db}
}

// CreateItem создает новый товар и возвращает его ID.
// Перед вставкой устанавливает контекст пользователя (для триггеров аудита).
func (r *ItemRepo) CreateItem(ctx context.Context, item domain.Item, actorID uuid.UUID, actorRole domain.UserRole) (uuid.UUID, error) {
	tx, err := r.db.Master.BeginTx(ctx, nil)
	if err != nil {
		return uuid.Nil, errutils.Wrap("failed to begin tx", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := r.setActorContext(ctx, tx, actorID, actorRole); err != nil {
		return uuid.Nil, err
	}

	query := `
        INSERT INTO items (sku, title, description, quantity, created_by)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id;
    `

	var id uuid.UUID
	if err := tx.QueryRowContext(ctx, query,
		item.Sku,
		item.Title,
		item.Description,
		item.Quantity,
		item.CreatedBy,
	).Scan(&id); err != nil {
		if isUniqueViolation(err) {
			return uuid.Nil, errutils.Wrap("failed to create item", repo.ErrItemExists)
		}
		return uuid.Nil, errutils.Wrap("failed to create item", err)
	}

	if err := tx.Commit(); err != nil {
		return uuid.Nil, errutils.Wrap("failed to commit tx", err)
	}

	return id, nil
}

// GetItemByID получает товар по его ID.
func (r *ItemRepo) GetItemByID(ctx context.Context, id uuid.UUID) (domain.Item, error) {
	query := `
        SELECT id, sku, title, description, quantity, created_by, created_at, updated_at
        FROM items
        WHERE id = $1;
    `

	var item domain.Item
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.Sku,
		&item.Title,
		&item.Description,
		&item.Quantity,
		&item.CreatedBy,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Item{}, errutils.Wrap("failed to scan", repo.ErrItemNotFound)
		}
		return domain.Item{}, errutils.Wrap("failed to scan", err)
	}

	return item, nil
}

// GetAllItems возвращает все товары, с возможностью фильтрации по названию или артикулу.
func (r *ItemRepo) GetAllItems(ctx context.Context, search *string) ([]domain.Item, error) {
	query := `
        SELECT id, sku, title, description, quantity, created_by, created_at, updated_at
        FROM items
    `

	var args []any
	if search != nil && *search != "" {
		query += " WHERE LOWER(title) LIKE $1 OR LOWER(sku) LIKE $1"
		args = append(args, "%"+strings.ToLower(*search)+"%")
	}

	query += " ORDER BY created_at DESC;"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errutils.Wrap("failed to get items", err)
	}
	defer rows.Close()

	var items []domain.Item
	for rows.Next() {
		var item domain.Item
		if err := rows.Scan(
			&item.ID,
			&item.Sku,
			&item.Title,
			&item.Description,
			&item.Quantity,
			&item.CreatedBy,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, errutils.Wrap("failed to scan item", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// UpdateItem обновляет товар и фиксирует изменение в истории через триггеры.
func (r *ItemRepo) UpdateItem(ctx context.Context, item domain.Item, actorID uuid.UUID, actorRole domain.UserRole) error {
	tx, err := r.db.Master.BeginTx(ctx, nil)
	if err != nil {
		return errutils.Wrap("failed to begin tx", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := r.setActorContext(ctx, tx, actorID, actorRole); err != nil {
		return err
	}

	query := `
        UPDATE items
        SET sku = $1,
            title = $2,
            description = $3,
            quantity = $4,
            updated_at = NOW()
        WHERE id = $5;
    `

	res, err := tx.ExecContext(ctx, query,
		item.Sku,
		item.Title,
		item.Description,
		item.Quantity,
		item.ID,
	)
	if err != nil {
		return errutils.Wrap("failed to update item", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return errutils.Wrap("failed to get affected rows number", err)
	}

	if rows == 0 {
		return repo.ErrItemNotFound
	}

	if err := tx.Commit(); err != nil {
		return errutils.Wrap("failed to commit tx", err)
	}

	return nil
}

// DeleteItem удаляет товар. Триггер сохранит запись в истории.
func (r *ItemRepo) DeleteItem(ctx context.Context, id, actorID uuid.UUID, actorRole domain.UserRole) error {
	tx, err := r.db.Master.BeginTx(ctx, nil)
	if err != nil {
		return errutils.Wrap("failed to begin tx", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := r.setActorContext(ctx, tx, actorID, actorRole); err != nil {
		return err
	}

	query := `DELETE FROM items WHERE id = $1;`

	res, err := tx.ExecContext(ctx, query, id)
	if err != nil {
		return errutils.Wrap("failed to delete item", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return errutils.Wrap("failed to get affected rows number", err)
	}

	if rows == 0 {
		return repo.ErrItemNotFound
	}

	if err := tx.Commit(); err != nil {
		return errutils.Wrap("failed to commit tx", err)
	}

	return nil
}

func (r *ItemRepo) GetItemHistory(
	ctx context.Context,
	itemID uuid.UUID,
	from, to *time.Time,
	userID *uuid.UUID,
	action *string,
) ([]domain.ItemHistory, error) {

	query := `
        SELECT id, item_id, action, actor_id, actor_role, recorded_at, old_data, new_data
        FROM item_history
        WHERE item_id = $1
    `
	args := []any{itemID}
	argIdx := 2

	if from != nil {
		query += fmt.Sprintf(" AND recorded_at >= $%d", argIdx)
		args = append(args, *from)
		argIdx++
	}

	if to != nil {
		query += fmt.Sprintf(" AND recorded_at <= $%d", argIdx)
		args = append(args, *to)
		argIdx++
	}

	if userID != nil {
		query += fmt.Sprintf(" AND actor_id = $%d", argIdx)
		args = append(args, *userID)
		argIdx++
	}

	if action != nil && *action != "" {
		query += fmt.Sprintf(" AND action = $%d", argIdx)
		args = append(args, *action)
		argIdx++
	}

	query += " ORDER BY recorded_at DESC;"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errutils.Wrap("failed to get item history", err)
	}
	defer rows.Close()

	var history []domain.ItemHistory
	var oldDataBytes, newDataBytes []byte

	for rows.Next() {
		var h domain.ItemHistory
		if err := rows.Scan(
			&h.ID, &h.ItemID, &h.Action, &h.ActorID, &h.ActorRole,
			&h.RecordedAt, &oldDataBytes, &newDataBytes,
		); err != nil {
			return nil, errutils.Wrap("failed to scan history", err)
		}

		if len(oldDataBytes) > 0 {
			var m map[string]interface{}
			if err := json.Unmarshal(oldDataBytes, &m); err != nil {
				return nil, errutils.Wrap("failed to unmarshal old_data", err)
			}
			h.OldData = m
		}

		if len(newDataBytes) > 0 {
			var m map[string]interface{}
			if err := json.Unmarshal(newDataBytes, &m); err != nil {
				return nil, errutils.Wrap("failed to unmarshal new_data", err)
			}
			h.NewData = m
		}

		history = append(history, h)
	}

	return history, nil
}

func (r *ItemRepo) GetTwoHistories(ctx context.Context, itemID uuid.UUID, id1, id2 int) (domain.ItemHistory, domain.ItemHistory, error) {
	var h1, h2 domain.ItemHistory

	q := `SELECT id, item_id, action, actor_id, actor_role, recorded_at, old_data, new_data 
		  FROM item_history WHERE item_id = $1 AND id = $2`

	// Helper для сканирования и декодирования JSON
	scanHistory := func(id int) (domain.ItemHistory, error) {
		var h domain.ItemHistory
		var oldDataBytes, newDataBytes []byte

		if err := r.db.QueryRowContext(ctx, q, itemID, id).Scan(
			&h.ID, &h.ItemID, &h.Action, &h.ActorID,
			&h.ActorRole, &h.RecordedAt, &oldDataBytes, &newDataBytes,
		); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return domain.ItemHistory{}, repo.ErrItemHistoryNotFound
			}
			return domain.ItemHistory{}, errutils.Wrap("failed to scan", err)
		}

		if len(oldDataBytes) > 0 {
			var m map[string]interface{}
			if err := json.Unmarshal(oldDataBytes, &m); err != nil {
				return domain.ItemHistory{}, errutils.Wrap("failed to unmarshal old_data", err)
			}
			h.OldData = m
		}

		if len(newDataBytes) > 0 {
			var m map[string]interface{}
			if err := json.Unmarshal(newDataBytes, &m); err != nil {
				return domain.ItemHistory{}, errutils.Wrap("failed to unmarshal new_data", err)
			}
			h.NewData = m
		}

		return h, nil
	}

	var err error
	h1, err = scanHistory(id1)
	if err != nil {
		return domain.ItemHistory{}, domain.ItemHistory{}, err
	}

	h2, err = scanHistory(id2)
	if err != nil {
		return domain.ItemHistory{}, domain.ItemHistory{}, err
	}

	return h1, h2, nil
}

// setActorContext устанавливает session variables для триггера аудита.
func (r *ItemRepo) setActorContext(ctx context.Context, tx *sql.Tx, actorID uuid.UUID, actorRole domain.UserRole) error {
	if actorID == uuid.Nil {
		return nil
	}

	if _, err := tx.ExecContext(ctx,
		`SELECT set_config('app.current_user_id', $1, true)`,
		actorID.String(),
	); err != nil {
		return errutils.Wrap("failed to set session user id", err)
	}

	if actorRole != "" {
		if _, err := tx.ExecContext(ctx,
			`SELECT set_config('app.current_user_role', $1, true)`,
			string(actorRole),
		); err != nil {
			return errutils.Wrap("failed to set session user role", err)
		}
	}

	return nil
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}
