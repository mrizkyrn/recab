package utils

import (
	"regexp"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	// Get the validator instance from Gin
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		validate = v

		// Register custom validation rules
		validate.RegisterValidation("username", validateUsername)
		validate.RegisterValidation("fullname", validateFullName)
	}
}

// GetValidator returns the validator instance
func GetValidator() *validator.Validate {
	return validate
}

// ValidateStruct validates a struct
func ValidateStruct(s interface{}) error {
	return validate.Struct(s)
}

// Custom validation functions
func validateUsername(fl validator.FieldLevel) bool {
	username := fl.Field().String()

	// Username must be alphanumeric and may contain underscores
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]+$`, username)
	return matched
}

func validateFullName(fl validator.FieldLevel) bool {
	fullName := fl.Field().String()

	// Full name should contain only letters, spaces, dots, apostrophes, and hyphens
	matched, _ := regexp.MatchString(`^[a-zA-Z\s.\'-]+$`, fullName)
	if !matched {
		return false
	}

	// Should contain at least one letter
	hasLetter := regexp.MustCompile(`[a-zA-Z]`).MatchString(fullName)

	// Should not be all spaces
	trimmed := strings.TrimSpace(fullName)

	return hasLetter && len(trimmed) > 0
}
