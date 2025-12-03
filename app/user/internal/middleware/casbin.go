package middleware

import (
	"context"
	"fmt"

	"helloworld/app/user/internal/biz"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	kratosjwt "github.com/go-kratos/kratos/v2/middleware/auth/jwt"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/golang-jwt/jwt/v5"
)

// Casbin returns a middleware that enforces Casbin policies
func Casbin(uc *biz.CasbinUsecase) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// Extract JWT claims from context using Kratos helper
			claims, ok := kratosjwt.FromContext(ctx)
			if !ok {
				return nil, errors.Unauthorized("UNAUTHORIZED", "missing JWT claims")
			}

			mapClaims, ok := claims.(jwt.MapClaims)
			if !ok {
				return nil, errors.Unauthorized("UNAUTHORIZED", "invalid JWT claims")
			}

			userID, ok := mapClaims["user_id"]
			if !ok {
				return nil, errors.Unauthorized("UNAUTHORIZED", "missing user_id in JWT")
			}

			// Convert user_id to string with strict type assertion
			var userIDStr string
			switch v := userID.(type) {
			case string:
				userIDStr = v
			case float64:
				// JWT numeric values are often float64
				userIDStr = fmt.Sprintf("%.0f", v)
			default:
				return nil, errors.Unauthorized("UNAUTHORIZED", fmt.Sprintf("invalid user_id type in JWT: %T", userID))
			}

			// Get operation from context (set by Kratos transport)
			var operation string
			if info, ok := transport.FromServerContext(ctx); ok {
				operation = info.Operation()
			}

			if operation == "" {
				// If operation is not set, allow the request
				log.Infof("Casbin: operation not found in context for user %s, allowing request", userIDStr)
				return handler(ctx, req)
			}

			// Get action from request method (default to "access")
			action := "access"
			if tr, ok := transport.FromServerContext(ctx); ok {
				if ht, ok := tr.(http.Transporter); ok {
					action = ht.Request().Method
				}
			}

			// Enforce Casbin policy
			// Format: user_id, resource (operation), action (method)
			allowed, err := uc.Enforce(ctx, userIDStr, operation, action)
			if err != nil {
				log.Errorf("Casbin Enforce error for user %s on operation %s: %v", userIDStr, operation, err)
				return nil, errors.InternalServer("CASBIN_ERROR", err.Error())
			}

			// Log enforcement result
			log.Infof("Casbin Enforce: sub=%s, obj=%s, act=%s, allowed=%v", userIDStr, operation, action, allowed)

			if !allowed {
				log.Warnf("Casbin Enforce denied for user %s on operation %s", userIDStr, operation)
				return nil, errors.Forbidden("PERMISSION_DENIED", fmt.Sprintf("user %s is not allowed to access %s", userIDStr, operation))
			}

			log.Infof("Casbin Enforce allowed for user %s on operation %s", userIDStr, operation)
			return handler(ctx, req)
		}
	}
}
