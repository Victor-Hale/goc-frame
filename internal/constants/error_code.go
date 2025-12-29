package constants

import (
	"net/http"
)

type ErrorCode string

func (ec ErrorCode) Error() string {
	return string(ec)
}

type ErrorType string

type ErrorInfo struct {
	Code     ErrorCode
	HTTPCode int
	Type     ErrorType
}

// Error type constant
const (
	TypeInternalError ErrorType = "InternalError"
	TypeValidation    ErrorType = "ValidationError"
	TypeNotFound      ErrorType = "NotFound"
	TypeUnauthorized  ErrorType = "Unauthorized"
	TypeForbidden     ErrorType = "Forbidden"
	TypeBusinessError ErrorType = "BusinessError"
	TypeDBError       ErrorType = "DBError"
	TypeServiceError  ErrorType = "ServiceError"
)

const (
	// ErrInternalServer Error type constant
	ErrInternalServer   ErrorCode = "E000001"
	ErrValidationFailed ErrorCode = "E000002"
	ErrNotFound         ErrorCode = "E000003"
	ErrUnauthorized     ErrorCode = "E000004"
	ErrForbidden        ErrorCode = "E000005"
	ErrDBError          ErrorCode = "E000006"
	ErrServiceError     ErrorCode = "E000007"
	ErrInvalidParameter ErrorCode = "E000008"
	// ErrValidationRequired Error Validation type constant
	ErrValidationRequired  ErrorCode = "E100001"
	ErrValidationEmail     ErrorCode = "E100002"
	ErrValidationMin       ErrorCode = "E100003"
	ErrValidationMax       ErrorCode = "E100004"
	ErrValidationEqField   ErrorCode = "E100005"
	ErrValidationIn        ErrorCode = "E100006"
	ErrValidationInteger   ErrorCode = "E100007"
	ErrValidationStringMin ErrorCode = "E100008"
	ErrValidationNumberMin ErrorCode = "E100009"
	ErrValidationArrayMin  ErrorCode = "E100010"
	ErrValidationLen       ErrorCode = "E100011"
)

var errorMap = map[ErrorCode]ErrorInfo{
	// system error
	ErrInternalServer:   {Code: ErrInternalServer, HTTPCode: http.StatusInternalServerError, Type: TypeInternalError},
	ErrValidationFailed: {Code: ErrValidationFailed, HTTPCode: http.StatusUnprocessableEntity, Type: TypeValidation},
	ErrNotFound:         {Code: ErrNotFound, HTTPCode: http.StatusNotFound, Type: TypeNotFound},
	ErrUnauthorized:     {Code: ErrUnauthorized, HTTPCode: http.StatusUnauthorized, Type: TypeUnauthorized},
	ErrForbidden:        {Code: ErrForbidden, HTTPCode: http.StatusForbidden, Type: TypeForbidden},
	ErrDBError:          {Code: ErrDBError, HTTPCode: http.StatusInternalServerError, Type: TypeDBError},
	ErrServiceError:     {Code: ErrServiceError, HTTPCode: http.StatusInternalServerError, Type: TypeServiceError},
	ErrInvalidParameter: {Code: ErrInvalidParameter, HTTPCode: http.StatusBadRequest, Type: TypeValidation},

	// validation error
	ErrValidationRequired:  {Code: ErrValidationRequired, HTTPCode: http.StatusUnprocessableEntity, Type: TypeValidation},
	ErrValidationEmail:     {Code: ErrValidationEmail, HTTPCode: http.StatusUnprocessableEntity, Type: TypeValidation},
	ErrValidationMin:       {Code: ErrValidationMin, HTTPCode: http.StatusUnprocessableEntity, Type: TypeValidation},
	ErrValidationMax:       {Code: ErrValidationMax, HTTPCode: http.StatusUnprocessableEntity, Type: TypeValidation},
	ErrValidationEqField:   {Code: ErrValidationEqField, HTTPCode: http.StatusUnprocessableEntity, Type: TypeValidation},
	ErrValidationIn:        {Code: ErrValidationIn, HTTPCode: http.StatusUnprocessableEntity, Type: TypeValidation},
	ErrValidationInteger:   {Code: ErrValidationInteger, HTTPCode: http.StatusUnprocessableEntity, Type: TypeValidation},
	ErrValidationStringMin: {Code: ErrValidationStringMin, HTTPCode: http.StatusUnprocessableEntity, Type: TypeValidation},
	ErrValidationNumberMin: {Code: ErrValidationNumberMin, HTTPCode: http.StatusUnprocessableEntity, Type: TypeValidation},
	ErrValidationArrayMin:  {Code: ErrValidationArrayMin, HTTPCode: http.StatusUnprocessableEntity, Type: TypeValidation},
	ErrValidationLen:       {Code: ErrValidationLen, HTTPCode: http.StatusUnprocessableEntity, Type: TypeValidation},
}

// ValidationTypeMap Verify the mapping from the type to the error code
var ValidationTypeMap = map[string]ErrorCode{
	"required":         ErrValidationRequired,
	"email":            ErrValidationEmail,
	"min":              ErrValidationMin,
	"max":              ErrValidationMax,
	"eqfield":          ErrValidationEqField,
	"eq":               ErrValidationEqField,
	"nefield":          ErrValidationEqField,
	"gtfield":          ErrValidationMin,
	"gtefield":         ErrValidationMin,
	"ltfield":          ErrValidationMax,
	"ltefield":         ErrValidationMax,
	"in":               ErrValidationIn,
	"oneof":            ErrValidationIn,
	"int":              ErrValidationInteger,
	"integer":          ErrValidationInteger,
	"number":           ErrValidationNumberMin,
	"numeric":          ErrValidationNumberMin,
	"len":              ErrValidationLen,
	"stringmin":        ErrValidationStringMin,
	"arraymin":         ErrValidationArrayMin,
	"alphanum":         ErrValidationRequired,
	"alpha":            ErrValidationRequired,
	"url":              ErrValidationRequired,
	"uuid":             ErrValidationRequired,
	"hexadecimal":      ErrValidationRequired,
	"hexcolor":         ErrValidationRequired,
	"rgb":              ErrValidationRequired,
	"rgba":             ErrValidationRequired,
	"hsl":              ErrValidationRequired,
	"hsla":             ErrValidationRequired,
	"json":             ErrValidationRequired,
	"multibyte":        ErrValidationRequired,
	"ascii":            ErrValidationRequired,
	"printascii":       ErrValidationRequired,
	"base64":           ErrValidationRequired,
	"base64url":        ErrValidationRequired,
	"contains":         ErrValidationRequired,
	"containsany":      ErrValidationRequired,
	"containsrune":     ErrValidationRequired,
	"excludes":         ErrValidationRequired,
	"excludesall":      ErrValidationRequired,
	"excludesrune":     ErrValidationRequired,
	"startswith":       ErrValidationRequired,
	"endswith":         ErrValidationRequired,
	"startsnotwith":    ErrValidationRequired,
	"endsnotwith":      ErrValidationRequired,
	"ip":               ErrValidationRequired,
	"ipv4":             ErrValidationRequired,
	"ipv6":             ErrValidationRequired,
	"cidr":             ErrValidationRequired,
	"cidrv4":           ErrValidationRequired,
	"cidrv6":           ErrValidationRequired,
	"tcp_addr":         ErrValidationRequired,
	"tcp4_addr":        ErrValidationRequired,
	"tcp6_addr":        ErrValidationRequired,
	"udp_addr":         ErrValidationRequired,
	"udp4_addr":        ErrValidationRequired,
	"udp6_addr":        ErrValidationRequired,
	"ip_addr":          ErrValidationRequired,
	"ip4_addr":         ErrValidationRequired,
	"ip6_addr":         ErrValidationRequired,
	"unix_addr":        ErrValidationRequired,
	"mac":              ErrValidationRequired,
	"hostname":         ErrValidationRequired,
	"hostname_rfc1123": ErrValidationRequired,
	"fqdn":             ErrValidationRequired,
	"unique":           ErrValidationIn,
}

// HTTPStatus @Description: Obtain the HTTP status code
// @return int
func (ec ErrorCode) HTTPStatus() int {
	if info, exists := errorMap[ec]; exists {
		return info.HTTPCode
	}
	return http.StatusInternalServerError
}

// GetErrorType @Description: Get the error type
// @return ErrorType
func (ec ErrorCode) GetErrorType() ErrorType {
	if info, exists := errorMap[ec]; exists {
		return info.Type
	}
	return TypeInternalError
}

// GetErrorInfo @Description: Get the complete error message
// @return ErrorInfo
func (ec ErrorCode) GetErrorInfo() ErrorInfo {
	if info, exists := errorMap[ec]; exists {
		return info
	}
	return ErrorInfo{
		Code:     ec,
		HTTPCode: http.StatusInternalServerError,
		Type:     TypeInternalError,
	}
}

// IsValid @Description: Check whether the error code is valid
// @return bool
func (ec ErrorCode) IsValid() bool {
	_, exists := errorMap[ec]
	return exists
}

// GetErrorCodeByType @Description: Get error code by validation type
// @param validationType
// @return ErrorCode
func GetErrorCodeByType(validationType string) ErrorCode {
	if code, exists := ValidationTypeMap[validationType]; exists {
		return code
	}
	return ErrValidationFailed
}
