package web

import (
	"errors"
	"goc/internal/constants"
	goclog "goc/logs"
	"goc/pkg/goc"
	"goc/pkg/validation"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Errors  []ErrorItem `json:"errors"`
}

type ErrorItem struct {
	Code    constants.ErrorCode `json:"code"`
	Type    constants.ErrorType `json:"type"`
	Message string              `json:"message"`
}

type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
}

// RespondError @Description: error response
// @param c
// @param err
func RespondError(c *gin.Context, err error) {
	goclog.Error(err)
	var validationErr *validation.Error
	if errors.As(err, &validationErr) {
		validationErr.Render(c)
		return
	}

	var appErr *goc.AppError
	if errors.As(err, &appErr) {
		errorResponse := ErrorResponse{
			Success: false,
			Data:    nil,
			Errors: []ErrorItem{
				{
					Code:    appErr.Code,
					Type:    appErr.Type,
					Message: appErr.Message,
				},
			},
		}
		c.JSON(appErr.HttpCode, errorResponse)
		return
	}

	var errorCode constants.ErrorCode
	if errors.As(err, &errorCode) && errorCode.IsValid() {
		errorInfo := errorCode.GetErrorInfo()
		errorResponse := ErrorResponse{
			Success: false,
			Data:    nil,
			Errors: []ErrorItem{
				{
					Code:    errorInfo.Code,
					Type:    errorInfo.Type,
					Message: err.Error(),
				},
			},
		}
		c.JSON(errorInfo.HTTPCode, errorResponse)
		return
	}

	errorResponse := ErrorResponse{
		Success: false,
		Data:    nil,
		Errors: []ErrorItem{
			{
				Code:    constants.ErrInternalServer,
				Type:    constants.TypeInternalError,
				Message: "Internal server error",
			},
		},
	}
	c.JSON(constants.ErrInternalServer.HTTPStatus(), errorResponse)
}

// RespondSuccess @Description: success response
// @param c
// @param data
func RespondSuccess(c *gin.Context, data interface{}) {
	response := SuccessResponse{
		Success: true,
		Data:    data,
	}
	c.JSON(200, response)
}

// RespondSuccessWithMessage @Description: success response with custom message
// @param c
// @param data
// @param message
func RespondSuccessWithMessage(c *gin.Context, data interface{}, message string) {
	response := struct {
		Success bool        `json:"success"`
		Data    interface{} `json:"data"`
		Errors  interface{} `json:"errors"`
		Message string      `json:"message,omitempty"`
	}{
		Success: true,
		Data:    data,
		Errors:  nil,
		Message: message,
	}
	c.JSON(200, response)
}

// RespondSuccessWithCode @Description: success response with custom status code
// @param c
// @param statusCode
// @param data
func RespondSuccessWithCode(c *gin.Context, statusCode int, data interface{}) {
	response := SuccessResponse{
		Success: true,
		Data:    data,
	}
	c.JSON(statusCode, response)
}

// RespondPaginated @Description: paginated success response
// @param c
// @param data
// @param pagination
func RespondPaginated(c *gin.Context, data interface{}, pagination interface{}) {
	response := struct {
		Success    bool        `json:"success"`
		Data       interface{} `json:"data"`
		Errors     interface{} `json:"errors"`
		Pagination interface{} `json:"pagination,omitempty"`
	}{
		Success:    true,
		Data:       data,
		Errors:     nil,
		Pagination: pagination,
	}
	c.JSON(200, response)
}
