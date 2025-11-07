package dto

import "github.com/google/uuid"

type CreateItem struct {
	Sku         string `json:"sku" validate:"required,min=2,max=64"`     // Артикул обязателен, от 2 до 64 символов
	Title       string `json:"title" validate:"required,min=2,max=128"`  // Название обязательно
	Description string `json:"description" validate:"omitempty,max=512"` // Необязательно, максимум 512 символов
	Quantity    int    `json:"quantity" validate:"required,gte=0"`       // Кол-во ≥ 0 и ≤ 100000
}

type GetItem struct {
	ID          uuid.UUID `json:"id"`
	Sku         string    `json:"sku"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Quantity    int       `json:"quantity"`
}

type Items struct {
	Items []GetItem `json:"items"`
}

type UpdateItem struct {
	Sku         string `json:"sku" validate:"required,min=2,max=64"`
	Title       string `json:"title" validate:"required,min=2,max=128"`
	Description string `json:"description" validate:"omitempty,max=512"`
	Quantity    int    `json:"quantity" validate:"required,gte=0"`
}
