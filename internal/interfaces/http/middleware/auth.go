package middleware

import (
	"errors"
	"goc/internal/constants"
	goclog "goc/logs"
	"goc/pkg/goc"
	"goc/pkg/jwt"
	"goc/pkg/web"
	"strconv"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

const (
	UserIDKey = "user_id"
)

var (
	jwtManager *jwt.Manager
	jwtOnce    sync.Once
)

// AuthMiddleware
//
//	@Description: auth token check middleware
//	@param jwtManager
//	@return gin.HandlerFunc
func AuthMiddleware() gin.HandlerFunc {
	jwtOnce.Do(func() {
		var err error
		jwtManager, err = jwt.NewJWTManager()
		if err != nil {
			goclog.Error("Failed to initialize JWT manager: " + err.Error())
			goclog.Panic("Failed to initialize JWT manager: " + err.Error())
		}
	})

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			web.RespondError(c, goc.Wrap(errors.New("authorization header is required"), constants.ErrUnauthorized))
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			web.RespondError(c, goc.Wrap(errors.New("invalid authorization format"), constants.ErrUnauthorized))
			c.Abort()
			return
		}

		tokenString := parts[1]

		payload, err := jwtManager.ParseToken(tokenString)
		if err != nil {
			web.RespondError(c, goc.Wrap(errors.New("invalid or expired token"), constants.ErrUnauthorized))
			c.Abort()
			return
		}

		userID, err := extractUserIDFromPayload(payload)
		if err != nil {
			web.RespondError(c, err)
			c.Abort()
			return
		}

		c.Set(UserIDKey, userID)
		c.Next()
	}
}

// extractUserIDFromPayload
//
//	@Description: extract user id from payload
//	@param payload
//	@return uint
//	@return error
func extractUserIDFromPayload(payload map[string]interface{}) (uint, error) {
	if userIDVal, exists := payload["user_id"]; exists {
		switch v := userIDVal.(type) {
		case float64:
			return uint(v), nil
		case int:
			return uint(v), nil
		case int64:
			return uint(v), nil
		case uint:
			return v, nil
		case uint64:
			return uint(v), nil
		case string:
			id, err := strconv.ParseUint(v, 10, 32)
			if err != nil {
				return 0, goc.Wrap(errors.New("valid user_id format in token"), constants.ErrUnauthorized)
			}
			return uint(id), nil
		case nil:
			return 0, goc.Wrap(errors.New("user_id is nil in token"), constants.ErrUnauthorized)
		default:
			return 0, goc.Wrap(errors.New("invalid user_id type in token"), constants.ErrUnauthorized)
		}
	}

	return 0, goc.Wrap(errors.New("user_id not found in token payload"), constants.ErrUnauthorized)
}
