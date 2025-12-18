package jwt

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/middleware/auth/jwt"
	jwtv5 "github.com/golang-jwt/jwt/v5"
)

// Claims represents the standard JWT claims used in this application
type Claims struct {
	UserID string `json:"user_id"`
	JTI    string `json:"jti"`
	jwtv5.RegisteredClaims
}

// Config holds JWT configuration
type Config struct {
	Key        string        `json:"key"`
	Expiration time.Duration `json:"expiration"`
	Issuer     string        `json:"issuer"`
	Audience   string        `json:"audience"`
}

// Validator provides unified JWT validation and parsing
type Validator struct {
	config Config
}

// NewValidator creates a new JWT validator
func NewValidator(config Config) *Validator {
	return &Validator{config: config}
}

// ParseToken parses and validates a JWT token string
func (v *Validator) ParseToken(tokenString string) (*Claims, error) {
	// First try to parse as MapClaims to handle flexible types
	token, err := jwtv5.ParseWithClaims(tokenString, jwtv5.MapClaims{}, func(token *jwtv5.Token) (interface{}, error) {
		return []byte(v.config.Key), nil
	}, jwtv5.WithLeeway(5*time.Second)) // 5 seconds clock skew tolerance

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	mapClaims, ok := token.Claims.(jwtv5.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	// Extract user_id with type conversion
	userID, ok := mapClaims["user_id"]
	if !ok {
		return nil, fmt.Errorf("missing user_id in token")
	}

	// Convert user_id to string
	var userIDStr string
	switch v := userID.(type) {
	case string:
		userIDStr = v
	case float64:
		userIDStr = fmt.Sprintf("%.0f", v)
	default:
		return nil, fmt.Errorf("invalid user_id type")
	}

	// Extract jti
	jti, _ := mapClaims["jti"].(string)

	// Extract standard claims
	registeredClaims := jwtv5.RegisteredClaims{}
	if iss, ok := mapClaims["iss"].(string); ok {
		registeredClaims.Issuer = iss
	}
	if aud, ok := mapClaims["aud"].(string); ok {
		registeredClaims.Audience = jwtv5.ClaimStrings{aud}
	}
	if iat, ok := mapClaims["iat"].(float64); ok {
		registeredClaims.IssuedAt = jwtv5.NewNumericDate(time.Unix(int64(iat), 0))
	}
	if exp, ok := mapClaims["exp"].(float64); ok {
		registeredClaims.ExpiresAt = jwtv5.NewNumericDate(time.Unix(int64(exp), 0))
	}

	// Basic validation of standard claims
	if v.config.Issuer != "" && registeredClaims.Issuer != v.config.Issuer {
		return nil, fmt.Errorf("invalid issuer")
	}

	if v.config.Audience != "" && len(registeredClaims.Audience) > 0 {
		found := false
		for _, aud := range registeredClaims.Audience {
			if aud == v.config.Audience {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("invalid audience")
		}
	}

	return &Claims{
		UserID:           userIDStr,
		JTI:              jti,
		RegisteredClaims: registeredClaims,
	}, nil
}

// ParseBearerToken extracts and parses a token from "Bearer <token>" format
func (v *Validator) ParseBearerToken(authHeader string) (*Claims, error) {
	if authHeader == "" {
		return nil, fmt.Errorf("missing authorization header")
	}

	// Parse "Bearer <token>"
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return nil, fmt.Errorf("invalid authorization header format")
	}

	return v.ParseToken(parts[1])
}

// FromContext extracts claims from Kratos JWT context
func FromContext(ctx context.Context) (*Claims, error) {
	token, ok := jwt.FromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("missing JWT token in context")
	}

	// In Kratos JWT middleware, the token is already the claims
	claims, ok := token.(jwtv5.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims type")
	}

	// Extract user_id
	userID, ok := claims["user_id"]
	if !ok {
		return nil, fmt.Errorf("missing user_id in token")
	}

	// Convert user_id to string
	var userIDStr string
	switch v := userID.(type) {
	case string:
		userIDStr = v
	case float64:
		userIDStr = fmt.Sprintf("%.0f", v)
	default:
		return nil, fmt.Errorf("invalid user_id type")
	}

	// Extract jti
	jti, _ := claims["jti"].(string)

	// Extract standard claims
	registeredClaims := jwtv5.RegisteredClaims{}
	if iss, ok := claims["iss"].(string); ok {
		registeredClaims.Issuer = iss
	}
	if aud, ok := claims["aud"].(string); ok {
		registeredClaims.Audience = jwtv5.ClaimStrings{aud}
	}
	if iat, ok := claims["iat"].(float64); ok {
		registeredClaims.IssuedAt = jwtv5.NewNumericDate(time.Unix(int64(iat), 0))
	}
	if exp, ok := claims["exp"].(float64); ok {
		registeredClaims.ExpiresAt = jwtv5.NewNumericDate(time.Unix(int64(exp), 0))
	}

	return &Claims{
		UserID:           userIDStr,
		JTI:              jti,
		RegisteredClaims: registeredClaims,
	}, nil
}

// CreateToken creates a new JWT token with standard claims
func (v *Validator) CreateToken(userID string, jti string) (string, error) {
	now := time.Now()
	claims := &Claims{
		UserID: userID,
		JTI:    jti,
		RegisteredClaims: jwtv5.RegisteredClaims{
			Issuer:    v.config.Issuer,
			Audience:  jwtv5.ClaimStrings{v.config.Audience},
			IssuedAt:  jwtv5.NewNumericDate(now),
			ExpiresAt: jwtv5.NewNumericDate(now.Add(v.config.Expiration)),
		},
	}

	token := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, claims)
	return token.SignedString([]byte(v.config.Key))
}

// DefaultConfig returns default JWT configuration
func DefaultConfig(key string) Config {
	return Config{
		Key:        key,
		Expiration: 24 * time.Hour,
		Issuer:     "helloworld",
		Audience:   "api",
	}
}
