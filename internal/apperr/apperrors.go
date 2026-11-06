package apperr

import "errors"

var (
	// ErrInvalidArgument — переданы некорректные данные (HTTP 400).
	ErrInvalidArgument = errors.New("invalid argument")

	// ErrNotFound — запрашиваемая сущность не найдена (HTTP 404).
	ErrNotFound = errors.New("not found")

	// ErrConflict — конфликт при создании записи (HTTP 409).
	ErrConflict = errors.New("conflict")
)
