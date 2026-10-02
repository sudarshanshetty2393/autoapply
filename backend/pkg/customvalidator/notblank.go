package customvalidator

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// NotBlankValidator fails for strings that are empty or only whitespace.
// Nil pointers pass; combine with "required" to forbid them.
func NotBlankValidator(fl validator.FieldLevel) bool {
	field := fl.Field()

	if field.Kind() == reflect.Pointer {
		if field.IsNil() {
			return true
		}
		field = field.Elem()
	}

	if field.Kind() != reflect.String {
		return true
	}

	return strings.TrimSpace(field.String()) != ""
}
