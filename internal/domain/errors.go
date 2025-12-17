package domain

import "errors"

var (
	// ErrSubscriptionNotFound возвращается когда подписка не найдена
	ErrSubscriptionNotFound = errors.New("subscription not found")

	// ErrInvalidRequest возвращается при невалидных данных запроса
	ErrInvalidRequest = errors.New("invalid request")

	// ErrInvalidDate возвращается при неправильном формате даты
	ErrInvalidDate = errors.New("invalid date format (use MM-YYYY)")

	// ErrInvalidPrice возвращается при отрицательной стоимости
	ErrInvalidPrice = errors.New("price must be non-negative")

	// ErrInvalidUserID возвращается при невалидном UUID
	ErrInvalidUserID = errors.New("invalid user ID format (must be UUID)")

	// ErrDatabaseError возвращается при ошибке БД
	ErrDatabaseError = errors.New("database error")

	// ErrUnauthorized возвращается при отсутствии доступа
	ErrUnauthorized = errors.New("unauthorized")

	// ErrConflict возвращается при конфликте данных
	ErrConflict = errors.New("conflict")

	// ErrInternalServer возвращается при внутренней ошибке сервера
	ErrInternalServer = errors.New("internal server error")

	// ErrMissingParameter возвращается при отсутствии параметра
	ErrMissingParameter = errors.New("missing required parameter")
)
