package repo

import "errors"

var (
	ErrItemNotFound        = errors.New("item not found")
	ErrItemExists          = errors.New("item already exists")
	ErrItemHistoryNotFound = errors.New("item history not found")
)
