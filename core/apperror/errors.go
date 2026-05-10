package apperror

import (
	"net/http"
	"strconv"
)

// AppError represents a domain error with an HTTP status code.
type AppError struct {
	Code    int    `json:"-"`
	Message string `json:"error"`
}

func (e *AppError) Error() string { return e.Message }

var (
	ErrNotFound     = &AppError{Code: http.StatusNotFound, Message: "recurso no encontrado"}
	ErrUnauthorized = &AppError{Code: http.StatusUnauthorized, Message: "no autorizado"}
	ErrForbidden    = &AppError{Code: http.StatusForbidden, Message: "acceso denegado"}
	ErrBadRequest   = &AppError{Code: http.StatusBadRequest, Message: "solicitud inválida"}
	ErrConflict     = &AppError{Code: http.StatusConflict, Message: "conflicto de datos"}
	ErrInternal     = &AppError{Code: http.StatusInternalServerError, Message: "error interno del servidor"}
)

func New(code int, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

func HTTPCode(err error) int {
	if ae, ok := err.(*AppError); ok {
		return ae.Code
	}
	return http.StatusInternalServerError
}

// ParseID parses a route parameter as a positive integer ID.
// Returns ErrBadRequest if the value is not a valid positive integer.
func ParseID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil || id <= 0 {
		return 0, New(http.StatusBadRequest, "id inválido: debe ser un entero positivo")
	}
	return id, nil
}

// ParseID64 parses a route parameter as a positive int64 ID.
func ParseID64(s string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return 0, New(http.StatusBadRequest, "id inválido: debe ser un entero positivo")
	}
	return id, nil
}

// ErrorResponse is the standard error body returned on failures.
// Used by Swagger documentation.
//
//	@Description	Error response
type ErrorResponse struct {
	Error string `json:"error" example:"mensaje descriptivo del error"`
}
