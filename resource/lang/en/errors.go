package en

import "goc/internal/constants"

var Messages = map[constants.ErrorCode]string{
	// System errors
	constants.ErrInternalServer:   "Internal server error",
	constants.ErrValidationFailed: "Request validation failed",
	constants.ErrNotFound:         "Resource not found",
	constants.ErrUnauthorized:     "Unauthorized access",
	constants.ErrForbidden:        "Access forbidden",
	constants.ErrDBError:          "Database operation error",
	constants.ErrServiceError:     "Service call error",
	constants.ErrInvalidParameter: "Illegal parameters",

	// Validation errors
	constants.ErrValidationRequired:  "{field} is required",
	constants.ErrValidationEmail:     "{field} must be a valid email address",
	constants.ErrValidationMin:       "{field} cannot be less than {param}",
	constants.ErrValidationMax:       "{field} cannot be greater than {param}",
	constants.ErrValidationEqField:   "{field} must be the same as {param}",
	constants.ErrValidationIn:        "{field} must be one of {param}",
	constants.ErrValidationInteger:   "{field} must be an integer",
	constants.ErrValidationStringMin: "{field} length cannot be less than {param} characters",
	constants.ErrValidationNumberMin: "{field} cannot be less than {param}",
	constants.ErrValidationArrayMin:  "{field} requires at least {param} elements",
	constants.ErrValidationLen:       "{field} length must be {param}",
}
