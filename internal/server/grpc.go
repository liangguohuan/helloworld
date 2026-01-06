package server

import (
	"context"

	authV1 "helloworld/api/auth/v1"
	baseV1 "helloworld/api/base/v1"
	"helloworld/internal/biz"
	"helloworld/internal/conf"
	"helloworld/internal/middleware"
	"helloworld/internal/service"

	"slices"

	"github.com/go-kratos/kratos/v2/log"
	jwt "github.com/go-kratos/kratos/v2/middleware/auth/jwt"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	selector "github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	jwtv5 "github.com/golang-jwt/jwt/v5"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(c *conf.Server, ac *conf.Auth, user *service.UserService, company *service.CompanyService, permission *service.PermissionService, casbinUc *biz.CasbinUsecase, logger log.Logger) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			tracing.Server(
				tracing.WithTracerProvider(nil), // Use global provider
			),
			middleware.TracingPayloadMiddleware(), // Custom middleware to capture payloads
			selector.Server(
				jwt.Server(func(token *jwtv5.Token) (any, error) {
					return []byte(ac.Key), nil
				}),
				middleware.Casbin(casbinUc),
			).Match(func(ctx context.Context, operation string) bool {
				log.Infof("gRPC Operation: %s", operation)
				// Check if operation is in whitelist
				return !slices.Contains(ac.Whitelist, operation)
			}).Build(),
			metrics.Server(),
		),
	}
	if c.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Grpc.Network))
	}
	if c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	authV1.RegisterUserServer(srv, user)
	authV1.RegisterPermissionServer(srv, permission)
	baseV1.RegisterCompanyServer(srv, company)
	return srv
}
