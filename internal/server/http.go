package server

import (
	"context"

	"helloworld/internal/biz"
	"helloworld/internal/conf"
	"helloworld/internal/data"
	"helloworld/internal/middleware"
	"helloworld/internal/pkg/http/response"
	"helloworld/internal/service"

	"slices"

	authV1 "helloworld/api/auth/v1"
	baseV1 "helloworld/api/base/v1"

	"github.com/go-kratos/kratos/v2/log"
	jwt "github.com/go-kratos/kratos/v2/middleware/auth/jwt"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	selector "github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	jwtv5 "github.com/golang-jwt/jwt/v5"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(c *conf.Server, ac *conf.Auth, dataLayer *data.Data, user *service.UserService, company *service.CompanyService, permission *service.PermissionService, task *service.TaskService, web *service.WebService, casbinUc *biz.CasbinUsecase, logger log.Logger) *kratoshttp.Server {
	var opts = []kratoshttp.ServerOption{
		kratoshttp.Filter(CORSFilter()),
		kratoshttp.Middleware(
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
				log.Infof("HTTP Operation: %s", operation)
				// Check if operation is in whitelist
				return !slices.Contains(ac.Whitelist, operation)
			}).Build(),
			metrics.Server(),
		),
		kratoshttp.ResponseEncoder(func(w kratoshttp.ResponseWriter, r *kratoshttp.Request, v any) error {
			if v == nil {
				return nil
			}
			codec, _ := kratoshttp.CodecForRequest(r, "Accept")

			// Create unified response
			var httpResp *response.Response

			// Check if v is already a *response.Response
			if r, ok := v.(*response.Response); ok {
				httpResp = r
			} else {
				// For now, wrap the response in success envelope
				// In the future, services should return *response.Response directly
				httpResp = response.Success(v)
			}

			w.Header().Set("Content-Type", "application/json")
			out, err := codec.Marshal(httpResp)
			if err != nil {
				return err
			}
			_, err = w.Write(out)
			return err
		}),
	}
	if c.Http.Network != "" {
		opts = append(opts, kratoshttp.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, kratoshttp.Address(c.Http.Addr))
	}
	if c.Http.Timeout != nil {
		opts = append(opts, kratoshttp.Timeout(c.Http.Timeout.AsDuration()))
	}
	srv := kratoshttp.NewServer(opts...)

	authV1.RegisterUserHTTPServer(srv, user)
	authV1.RegisterPermissionHTTPServer(srv, permission)
	baseV1.RegisterCompanyHTTPServer(srv, company)

	// Register extra routes
	service.RegisterUserHTTPServerExtra(srv, user)
	service.RegisterTaskHTTPServer(srv, task, dataLayer.RedisAddr())
	service.RegisterWebHTTPServer(srv, web)

	return srv
}
