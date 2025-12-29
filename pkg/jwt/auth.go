package jwt

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenExpired       = errors.New("token expired")
	NotFoundSecretKey     = errors.New("SECRET_KEY not found in environment, generating new key")
	NotGeneratedSecretKey = errors.New("failed to generate secret key")
)

type Claims struct {
	Payload map[string]interface{} `json:"payload"`
	jwt.RegisteredClaims
}

type Manager struct {
	secretKey []byte
}

// NewJWTManager @Description: Common jwt managers
// @return *Manager
// @return error
func NewJWTManager() (*Manager, error) {
	secretKey, err := getSecretKey()
	if err != nil {
		return nil, err
	}

	return &Manager{
		secretKey: secretKey,
	}, nil
}

// GenerateSecretKey @Description: Generate a 32-bit key
// @return []byte
// @return error
func GenerateSecretKey() ([]byte, error) {
	secretKey := make([]byte, 32)
	if _, err := rand.Read(secretKey); err != nil {
		return nil, NotGeneratedSecretKey
	}
	return secretKey, nil
}

// getSecretKey @Description: Get secret key
// @return []byte
// @return error
func getSecretKey() ([]byte, error) {
	_ = godotenv.Load()

	secretKeyStr := os.Getenv("SECRET_KEY")
	if secretKeyStr != "" {
		return []byte(secretKeyStr), nil
	}

	return nil, NotFoundSecretKey
}

// GenerateToken @Description: generate token
// @param payload
// @param exp
// @return string
// @return error
func (jm *Manager) GenerateToken(payload map[string]interface{}, exp time.Duration) (string, error) {
	if payload == nil {
		payload = make(map[string]interface{})
	}

	claims := &Claims{
		Payload: payload,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(exp)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(jm.secretKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return signedToken, nil
}

// ParseToken @Description: parse token
// @param tokenString
// @return map[string]interface{}
// @return error
func (jm *Manager) ParseToken(tokenString string) (map[string]interface{}, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Verification signature method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return jm.secretKey, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, ErrInvalidToken
	}

	return claims.Payload, nil
}

type PasswordHelper struct{}

// NewPasswordHelper @Description: new password helper
// @return *PasswordHelper
func NewPasswordHelper() *PasswordHelper {
	return &PasswordHelper{}
}

// HashPassword @Description: Hash password
// @param password
// @return string
// @return error
func (ph *PasswordHelper) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(hash), nil
}

// VerifyPassword @Description:Verify whether the password matches the hash value
// @param hashedPassword
// @param plainPassword
// @return error
func (ph *PasswordHelper) VerifyPassword(hashedPassword, plainPassword string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return errors.New("invalid password")
		}
		return fmt.Errorf("failed to verify password: %w", err)
	}
	return nil
}
