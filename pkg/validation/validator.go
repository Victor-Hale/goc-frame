package validation

import (
	"github.com/gin-gonic/gin"
)

// Validate @Description: validate
// @param c
// @param obj
// @return *errors.ValidationError
func Validate(c *gin.Context, obj interface{}) *Error {
	if err := c.ShouldBind(obj); err != nil {
		return NewFromBindError(err)
	}
	return nil
}
