package server

import (
	"context"
	v1 "helloworld/api/helloworld/v1"
	userV1 "helloworld/api/user/v1"
	"helloworld/app/user/internal/biz"
	"helloworld/app/user/internal/conf"
	casbinMiddleware "helloworld/app/user/internal/middleware"
	"helloworld/app/user/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	jwt "github.com/go-kratos/kratos/v2/middleware/auth/jwt"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	selector "github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	jwtv5 "github.com/golang-jwt/jwt/v5"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(c *conf.Server, ac *conf.Auth, greeter *service.GreeterService, user *service.UserService, company *service.CompanyService, permission *service.PermissionService, casbinUc *biz.CasbinUsecase, logger log.Logger) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			selector.Server(
				jwt.Server(func(token *jwtv5.Token) (interface{}, error) {
					return []byte(ac.Key), nil
				}),
				casbinMiddleware.Casbin(casbinUc),
			).Match(func(ctx context.Context, operation string) bool {
				log.Infof("gRPC Operation: %s", operation)
				if operation == "/api.user.v1.User/Login" || operation == "/api.user.v1.User/CreateUser" {
					return false
				}
				return true
			}).Build(),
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
	v1.RegisterGreeterServer(srv, greeter)
	userV1.RegisterUserServer(srv, user)
	userV1.RegisterCompanyServer(srv, company)
	userV1.RegisterPermissionServer(srv, permission)
	return srv
}
