package validation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()

	// Regisetring custom validators here if needed
	validate.RegisterValidation("taskstatus", validateTaskStatus)
	validate.RegisterValidation("taskpriority", validateTaskPriority)
}

func ValidateStruct(s any) error {
	return validate.Struct(s)
}

func FormatValidationErrors(err error) map[string]string {
	errors := make(map[string]string)

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, err := range validationErrors {
			field := strings.ToLower(err.Field())
			switch err.Tag() {
			case "required":
				errors[field] = fmt.Sprintf("%s is required", field)
			case "email":
				errors[field] = "Invalid email format"
			case "min":
				errors[field] = fmt.Sprintf("%s must be at least %s characters long", field, err.Param())
			case "max":
				errors[field] = fmt.Sprintf("%s must be at most %s characters long", field, err.Param())
			case "oneof":
				errors[field] = fmt.Sprintf("%s must be one of: %s", field, err.Param())
			case "hexcolor":
				errors[field] = "Invalid hex color format"
			default:
				errors[field] = fmt.Sprintf("%s validation failed", field)
			}
		}
	}

	return errors
}

func validateTaskStatus(fl validator.FieldLevel) bool {
	status := fl.Field().String()
	validStatuses := []string{"todo", "in_rpogress", "completed", "cancelled"}

	return slices.Contains(validStatuses, status)
}

func validateTaskPriority(fl validator.FieldLevel) bool {
	priority := fl.Field().String()
	validPriorities := []string{"low", "medium", "high", "urgent"}

	return slices.Contains(validPriorities, priority)
}

func BindAndValidate(c *gin.Context, obj any) error {
	if err := c.ShouldBindJSON(obj); err != nil {
		return err
	}

	return ValidateStruct(obj)
}
