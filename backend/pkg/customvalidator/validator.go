package customvalidator

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var FieldFriendlyMap = map[string]string{
	"gte":        "must be greater than or equal to %s",
	"gt":         "must be greater than %s",
	"lte":        "must be less than or equal to %s",
	"lt":         "must be less than %s",
	"required":   "is required",
	"notblank":   "must not be blank",
	"oneof":      "must be one of the allowed values",
	"email":      "must be a valid email",
	"url":        "must be a valid URL",
	"min":        "must be at least %s",
	"max":        "must be at most %s",
	"len":        "must have length %s",
	"alphanum":   "must contain only alphanumeric characters",
	"numeric":    "must contain only digits",
	"startswith": "must start with %s",
	"datetime":   "must be a date in the format YYYY-MM-DD",
	// Add more validator tags as needed
}

type CustomValidator struct {
	Validator *validator.Validate
}

func NewCustomValidator() *CustomValidator {
	v := validator.New()
	_ = v.RegisterValidation("notblank", NotBlankValidator)
	return &CustomValidator{Validator: v}
}

// ValidateStruct implements gin's binding.StructValidator. Non-struct values
// (slices, maps, scalars) are not validated.
func (cv *CustomValidator) ValidateStruct(obj interface{}) error {
	value := reflect.ValueOf(obj)
	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil
		}
		value = value.Elem()
	}

	if value.Kind() != reflect.Struct {
		return nil
	}

	if err := cv.Validator.Struct(obj); err != nil {
		return err
	}
	return nil
}

func (cv *CustomValidator) Engine() interface{} {
	return cv.Validator
}

// ConvertValidationErrorsGeneric turns validator errors into one readable message,
// e.g. "email must be a valid email, minCtc must be greater than or equal to 0".
func ConvertValidationErrorsGeneric(err error, obj interface{}) string {
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return err.Error()
	}

	msgs := make([]string, 0, len(verrs))
	for _, fe := range verrs {
		jsonField := getLabelName(fe, obj)
		tag := fe.Tag()
		param := fe.Param()

		if friendlyMsg, ok := FieldFriendlyMap[tag]; ok {
			if strings.Contains(friendlyMsg, "%s") {
				msgs = append(msgs, fmt.Sprintf("%s %s", jsonField, fmt.Sprintf(friendlyMsg, param)))
			} else {
				msgs = append(msgs, fmt.Sprintf("%s %s", jsonField, friendlyMsg))
			}
		} else {
			msgs = append(msgs, fmt.Sprintf("%s is invalid", jsonField))
		}
	}

	return strings.Join(msgs, ", ")
}

func getLabelName(fe validator.FieldError, obj interface{}) string {
	structType := reflect.TypeOf(obj)

	// Handle pointer-to-struct cases
	if structType.Kind() == reflect.Pointer {
		structType = structType.Elem()
	}

	// Example fe.StructNamespace(): "SearchProfile.Salary.Min"
	path := strings.Split(fe.StructNamespace(), ".")

	// Skip the first element (struct name) to get field path
	if len(path) > 1 {
		path = path[1:]
	}

	current := structType

	for i, part := range path {
		if current.Kind() != reflect.Struct {
			break
		}

		field, ok := current.FieldByName(part)
		if !ok {
			break
		}

		// Last field in path
		if i == len(path)-1 {
			if label := field.Tag.Get("label"); label != "" {
				return label
			}
			for _, tagName := range []string{"json", "form", "uri"} {
				if tag := strings.Split(field.Tag.Get(tagName), ",")[0]; tag != "" && tag != "-" {
					return tag
				}
			}
			return field.Name
		}

		current = field.Type
		if current.Kind() == reflect.Pointer {
			current = current.Elem()
		}
	}
	// Fallback: just return struct field name
	return fe.Field()
}
