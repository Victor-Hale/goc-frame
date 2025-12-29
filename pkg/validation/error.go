package validation

import (
	"encoding/json"
	"errors"
	"goc/internal/constants"
	"goc/resource/lang"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type ErrorData struct {
	Field string      `json:"field"`
	Value interface{} `json:"value,omitempty"`
}

type ErrorDetail struct {
	Code    constants.ErrorCode `json:"code"`
	Type    string              `json:"type"`
	Message string              `json:"message"`
	Data    ErrorData           `json:"data"`
}

type Error struct {
	Success bool          `json:"success"`
	Message string        `json:"message"`
	Errors  []ErrorDetail `json:"errors"`
}

func (v *Error) Error() string {
	return v.Message
}

func (v *Error) HTTPStatus() int {
	return constants.ErrValidationFailed.HTTPStatus()
}

func (v *Error) Render(c *gin.Context) {
	c.JSON(v.HTTPStatus(), v)
}

// NewFromBindError @Description: creates validation error from bind error
// @param bindErr
// @return *Error
func NewFromBindError(bindErr error) *Error {
	validationError := &Error{
		Success: false,
		Message: lang.GetMessage(constants.ErrValidationFailed, nil),
		Errors:  []ErrorDetail{},
	}

	var validationErrors validator.ValidationErrors
	if errors.As(bindErr, &validationErrors) {
		for _, fieldError := range validationErrors {
			detail := createErrorDetail(fieldError)
			validationError.Errors = append(validationError.Errors, detail)
		}
		return validationError
	}

	var unmarshalTypeError *json.UnmarshalTypeError
	if errors.As(bindErr, &unmarshalTypeError) {
		fieldName := extractSimpleFieldName(unmarshalTypeError.Field)
		validationError.Errors = append(validationError.Errors, ErrorDetail{
			Code:    constants.ErrInvalidParameter,
			Type:    string(constants.TypeValidation),
			Message: validationError.Message,
			Data:    ErrorData{Field: fieldName},
		})
		return validationError
	}

	validationError.Errors = append(validationError.Errors, ErrorDetail{
		Code:    constants.ErrValidationFailed,
		Type:    string(constants.TypeValidation),
		Message: validationError.Message,
		Data:    ErrorData{Field: "request"},
	})

	return validationError
}

func extractSimpleFieldName(fullPath string) string {
	parts := strings.Split(fullPath, ".")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return fullPath
}

// createErrorDetail @Description: create error detail
// @param fieldError
// @return ErrorDetail
func createErrorDetail(fieldError validator.FieldError) ErrorDetail {
	fieldName := fieldError.Field()
	tag := fieldError.Tag()

	errorType := getErrorTypeFromTag(tag)
	code := constants.GetErrorCodeByType(errorType)

	message := generateLocalizedErrorMessage(fieldError, errorType)

	return ErrorDetail{
		Code:    code,
		Type:    errorType,
		Message: message,
		Data: ErrorData{
			Field: fieldName,
			Value: fieldError.Value(),
		},
	}
}

// getErrorTypeFromTag @Description:get error type from tag
// @param tag
// @return string
func getErrorTypeFromTag(tag string) string {
	switch tag {
	case "required":
		return "required"
	case "email":
		return "email"
	case "min":
		return "min"
	case "max":
		return "max"
	case "eqfield", "eq", "nefield":
		return "eqfield"
	case "in", "oneof":
		return "in"
	case "int", "integer":
		return "int"
	case "number", "numeric":
		return "number"
	case "len":
		return "len"
	case "stringmin":
		return "stringmin"
	case "arraymin":
		return "arraymin"
	default:
		return tag
	}
}

// generateLocalizedErrorMessage @Description: generate localized error message
// @param fieldError
// @param errorType
// @return string
func generateLocalizedErrorMessage(fieldError validator.FieldError, errorType string) string {
	fieldName := fieldError.Field()

	params := map[string]string{
		"field": fieldName,
		"param": fieldError.Param(),
		"tag":   fieldError.Tag(),
	}

	code := constants.GetErrorCodeByType(errorType)
	return lang.GetMessage(code, params)
}
