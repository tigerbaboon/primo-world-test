package domains

import (
	"errors"
	"fmt"
	"net/http"
)

var (
	// General errors
	ErrInternalServerError = errors.New("internal server error")
	ErrInvalidRequestForm  = errors.New("invalid request form")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrValidateParameter   = "invalid parameter: %s (%s)"
	ErrValidateHeader      = "invalid header: %s (%s)"

	ErrProductNotFound      = errors.New("product not found")
	ErrProductAlreadyExists = errors.New("product already exists")
)

type ApiError struct {
	Code    int
	Message string
	Details interface{}
	Err     error
}

func (e *ApiError) Error() string {
	return e.Message
}
func (e *ApiError) Unwrap() error {
	return e.Err
}

func IsAPIError(err error) bool {
	_, ok := err.(*ApiError)
	return ok
}

func NewInternalError(err error) *ApiError {
	return &ApiError{
		Code:    http.StatusInternalServerError,
		Message: ErrInternalServerError.Error(),
		Err:     err,
	}
}

func NewNotFoundError(err error) *ApiError {
	return &ApiError{
		Code:    http.StatusNotFound,
		Message: err.Error(),
		Err:     err,
	}
}

func NewConflictError(err error) *ApiError {
	return &ApiError{
		Code:    http.StatusConflict,
		Message: err.Error(),
		Err:     err,
	}
}

func NewValidateFormError(err error) *ApiError {
	return &ApiError{
		Code:    http.StatusBadRequest,
		Message: ErrInvalidRequestForm.Error(),
		Details: err.Error(),
		Err:     err,
	}
}

func NewParameterError(field, message string) *ApiError {
	message = fmt.Sprintf(ErrValidateParameter, field, message)
	return &ApiError{
		Code:    http.StatusBadRequest,
		Message: message,
	}
}

func NewHeaderError(field, message string) *ApiError {
	message = fmt.Sprintf(ErrValidateHeader, field, message)
	return &ApiError{
		Code:    http.StatusBadRequest,
		Message: message,
	}
}

func NewUnauthorizedError(err error) *ApiError {
	return &ApiError{
		Code:    http.StatusUnauthorized,
		Message: ErrUnauthorized.Error(),
		Err:     err,
	}
}

func WrapRepoError(msg string, err error) error {
	return fmt.Errorf("repository: failed to %s: %w", msg, err)
}

func WrapUsecaseError(msg string, err error) error {
	return fmt.Errorf("usecase: failed to %s: %w", msg, err)
}

func WrapHandlerError(msg string, err error) error {
	return fmt.Errorf("handler: failed to %s: %w", msg, err)
}
