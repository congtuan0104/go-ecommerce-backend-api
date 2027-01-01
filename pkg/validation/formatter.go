package validation

import (
	"fmt"
	"reflect"

	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/response"
	"github.com/go-playground/validator/v10"
)

func FormatErrors(
	errs validator.ValidationErrors,
) []response.FieldError {

	fieldErrors := make([]response.FieldError, 0, len(errs))

	for _, err := range errs {
		fieldErrors = append(fieldErrors, response.FieldError{
			Field:   err.Field(),
			Message: getErrorMessage(err),
			Rule:    err.Tag(),
		})
	}

	return fieldErrors
}

func getErrorMessage(err validator.FieldError) string {
	field := err.Field()
	param := err.Param()

	switch err.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)

	case "email":
		return "Invalid email address"

	case "min":
		if err.Kind() == reflect.String {
			return fmt.Sprintf(
				"%s must be at least %s characters long",
				field, param,
			)
		}

		return fmt.Sprintf(
			"%s does not meet the minimum of %s",
			field, param,
		)

	case "max":
		if err.Kind() == reflect.String {
			return fmt.Sprintf(
				"%s must be no more than %s characters long",
				field, param,
			)
		}

		return fmt.Sprintf(
			"%s exceeds the maximum of %s",
			field, param,
		)

	case "eqfield":
		return fmt.Sprintf(
			"%s does not match the required field",
			field,
		)

	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}
