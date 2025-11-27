package middleware

import (
	"context"
	"fmt"
	"strconv"

	"helloworld/app/user/internal/biz"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/golang-jwt/jwt/v5"
)

// Casbin returns a middleware that enforces Casbin policies
func Casbin(uc *biz.CasbinUsecase) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// Extract JWT claims from context
			// In Kratos, JWT claims are stored in the context by the JWT middleware
			claims, ok := ctx.Value("claims").(jwt.MapClaims)
			if !ok {
				// Try alternative context key
				if claimsInterface := ctx.Value("jwt_claims"); claimsInterface != nil {
					claims, ok = claimsInterface.(jwt.MapClaims)
					if !ok {
						return nil, errors.Unauthorized("UNAUTHORIZED", "invalid JWT claims")
					}
				} else {
					return nil, errors.Unauthorized("UNAUTHORIZED", "missing JWT claims")
				}
			}

			userID, ok := claims["user_id"]
			if !ok {
				return nil, errors.Unauthorized("UNAUTHORIZED", "missing user_id in JWT")
			}

			// Convert user_id to string
			var userIDStr string
			switch v := userID.(type) {
			case float64:
				userIDStr = strconv.FormatInt(int64(v), 10)
			case int64:
				userIDStr = strconv.FormatInt(v, 10)
			case string:
				userIDStr = v
			default:
				return nil, errors.Unauthorized("UNAUTHORIZED", "invalid user_id type")
			}

			// Get operation from context (set by Kratos)
			operation, ok := ctx.Value("operation").(string)
			if !ok {
				// If operation is not set, allow the request
				return handler(ctx, req)
			}

			// Enforce Casbin policy
			// Format: user_id, resource (operation), action (read/write/delete)
			// For simplicity, we'll use the operation as the resource and "access" as the action
			allowed, err := uc.Enforce(userIDStr, operation, "access")
			if err != nil {
				return nil, errors.InternalServer("CASBIN_ERROR", err.Error())
			}

			if !allowed {
				return nil, errors.Forbidden("PERMISSION_DENIED", fmt.Sprintf("user %s is not allowed to access %s", userIDStr, operation))
			}

			return handler(ctx, req)
		}
	}
}
