package httphelper

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	errlst "github.com/Baymuhammet04/tekje/pkg/errors"
	"github.com/Baymuhammet04/tekje/pkg/logger"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"go.uber.org/zap"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type RestErr interface {
	Status() int
	Code() string
	Error() string
}

// AppError represents a structured application error.
type AppError struct {
	ErrStatus  int    `json:"status"`
	ErrCode    string `json:"code"`
	ErrMessage string `json:"err_message"`
}

// Error implements the error interface.
func (e *AppError) Error() string { return e.ErrMessage }
func (e *AppError) Status() int   { return e.ErrStatus }
func (e *AppError) Code() string  { return e.ErrCode }

// NewRestError creates a new AppError.
func NewRestError(status int, code, message string) *AppError {
	return &AppError{
		ErrStatus:  status,
		ErrCode:    code,
		ErrMessage: message,
	}
}

// Common Error constructors.
// BadRequest error.
func BadRequest(message string) *AppError {
	return NewRestError(http.StatusBadRequest, errlst.ErrBadRequest.Error(), message)
}

// NotFound error.
func NotFound(message string) *AppError {
	return NewRestError(http.StatusNotFound, errlst.ErrNotFound.Error(), message)
}

// InternalServerError error.
func InternalServerError(message string) *AppError {
	return NewRestError(http.StatusInternalServerError, errlst.ErrInternalServerError.Error(), message)
}

// Unauthorized error.
func Unauthorized(message string) *AppError {
	return NewRestError(http.StatusUnauthorized, errlst.ErrUnauthorized.Error(), message)
}

// Forbidden error.
func Forbidden(message string) *AppError {
	return NewRestError(http.StatusForbidden, errlst.ErrForbidden.Error(), message)
}

// Conflict error.
func Conflict(message string) *AppError {
	return NewRestError(http.StatusConflict, errlst.ErrConflict.Error(), message)
}

// Unprocessability error.
func UnprocessableEntity(message string) *AppError {
	return NewRestError(http.StatusUnprocessableEntity, errlst.ErrUnprocessableEntity.Error(), message)
}

// ServiceUnavailable error.
func ServiceUnavailable(message string) *AppError {
	return NewRestError(http.StatusTooManyRequests, errlst.ErrServiceUnavailable.Error(), message)
}

// ParseError - Automatically maps errors to structured responses.
func ParseError(err error) RestErr {
	switch {
	// Database errors.
	case errors.Is(err, pgx.ErrNoRows):
		return NotFound(err.Error())
	case errors.Is(err, pgx.ErrTooManyRows):
		return Conflict(err.Error())
	case strings.Contains(err.Error(), "not found"):
		return NotFound(err.Error())
	case errors.Is(err, errlst.ErrForbidden):
		return Forbidden(err.Error())
	case errors.Is(err, errlst.ErrUnprocessableEntity):
		return UnprocessableEntity(err.Error())
	// SQLSTATE errors.
	case strings.Contains(err.Error(), "SQLSTATE"):
		return ParseSQLError(err)

	// Validation errors.
	case errors.As(err, &validator.ValidationErrors{}):
		return ParseValidationError(err)

	// Custom RestErr handling.
	default:
		var restErr RestErr
		if errors.As(err, &restErr) {
			return restErr
		}

		return InternalServerError(err.Error())
	}
}

// ParseSQLError - Maps PostgreSQL errors to HTTP errors.
func ParseSQLError(err error) RestErr {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // Unique constraint violation.
			return Conflict(pgErr.Error())
		case "23503": // Foreign key violation.
			return BadRequest(pgErr.Error())
		case "23502": // Not null violation.
			return BadRequest(pgErr.Error())
		case "42601": // Syntax error.
			return BadRequest(pgErr.Error())
		}
	}

	return InternalServerError(err.Error())
}

// ParseValidationError - Converts validation errors to structured message.
func ParseValidationError(err error) RestErr {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		errorMsg := "Validation failed for: "
		for _, fieldErr := range validationErrs {
			errorMsg += fmt.Sprintf("%s (%s), ", fieldErr.Field(), fieldErr.Tag())
		}

		return BadRequest(strings.TrimSuffix(errorMsg, ", "))
	}

	return BadRequest("Invalid input data")
}

// WriteJSONError - Standardized error response handler for Fiber.
func WriteJSONError(c *fiber.Ctx, err error) error {
	parsedErr := ParseError(err)

	zapLogger, err := logger.NewZapLogger()
	if err != nil {
		return err
	}

	reqID, _ := c.Locals("req_id").(string)
	if reqID == "" {
		reqID = uuid.New().String()
	}

	zapLogger.Error("HTTP_ERROR_RESPONSE",
		zap.Int("status_code", parsedErr.Status()),
		zap.String("error_code", parsedErr.Code()),
		zap.String("error_message", parsedErr.Error()),
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
		zap.String("remote_addr", c.IP()),
		zap.String("req_id", reqID),
		zap.Error(err),
	)

	if parsedErr.Status() == http.StatusInternalServerError {
		return c.Status(parsedErr.Status()).JSON(fiber.Map{
			"status":      parsedErr.Status(), // 500
			"code":        parsedErr.Code(),   // internal server error
			"err_message": "internal server error",
		})
	}

	return c.Status(parsedErr.Status()).JSON(fiber.Map{
		"status":      parsedErr.Status(),
		"code":        parsedErr.Code(),
		"err_message": parsedErr.Error(),
	})
}
