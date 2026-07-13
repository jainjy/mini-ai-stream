package utils

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

// CustomValidator wraps the go-playground validator.
type CustomValidator struct {
	Validator *validator.Validate
}

// NewValidator creates a new CustomValidator.
func NewValidator() *CustomValidator {
	v := validator.New()
	return &CustomValidator{Validator: v}
}

// ValidateStruct validates a struct and returns a user-friendly error message.
func (cv *CustomValidator) ValidateStruct(s interface{}) error {
	err := cv.Validator.Struct(s)
	if err == nil {
		return nil
	}

	// Build a readable error message from validation errors.
	var msgs []string
	for _, err := range err.(validator.ValidationErrors) {
		msgs = append(msgs, formatValidationError(err))
	}

	return &ValidationError{Errors: msgs}
}

// ValidationError represents a validation error with multiple messages.
type ValidationError struct {
	Errors []string
}

func (e *ValidationError) Error() string {
	return strings.Join(e.Errors, "; ")
}

func formatValidationError(err validator.FieldError) string {
	field := err.Field()
	tag := err.Tag()
	param := err.Param()

	switch tag {
	case "required":
		return field + " is required"
	case "min":
		return field + " must be at least " + param + " characters"
	case "max":
		return field + " must be at most " + param + " characters"
	case "oneof":
		return field + " must be one of: " + strings.ReplaceAll(param, " ", ", ")
	default:
		return field + " is invalid"
	}
}
