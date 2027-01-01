package favorite

import (
	"errors"
	"fmt"
)

type InvalidFavoriteError struct{ Reason string }

func NewInvalidFavoriteError(reason string) *InvalidFavoriteError {
	return &InvalidFavoriteError{Reason: reason}
}

func (e *InvalidFavoriteError) Error() string {
	return e.Reason
}

type FavoritesFullError struct{ Limit int }

func NewFavoritesFullError(limit int) *FavoritesFullError {
	return &FavoritesFullError{Limit: limit}
}

func (e *FavoritesFullError) Error() string {
	return fmt.Sprintf("favorites are full: at most %d per account", e.Limit)
}

var ErrFavoritesFull = errors.New("favorites are full")
