package services

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

func FormatValidationErrors(validationErrors validator.ValidationErrors) map[string][]string {
	response := make(map[string][]string, len(validationErrors))

	for _, fieldErr := range validationErrors {
		field := fieldErr.Field()
		response[field] = append(response[field], formatFieldError(fieldErr))
	}

	return response
}

func formatFieldError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "this field is required"
	case "email":
		return "invalid email format"
	case "min":
		return fmt.Sprintf("must be at least %s characters long", fe.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters long", fe.Param())
	default:
		return fmt.Sprintf("failed validation on %s", fe.Tag())
	}
}
