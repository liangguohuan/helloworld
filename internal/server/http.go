package server

import (
	"context"
	nethttp "net/http"
	"path/filepath"
	"reflect"
	"runtime"

	authV1 "helloworld/api/auth/v1"
	baseV1 "helloworld/api/base/v1"
	"helloworld/internal/biz"
	"helloworld/internal/conf"
	"helloworld/internal/data"
	"helloworld/internal/graphql"
	casbinMiddleware "helloworld/internal/middleware"
	"helloworld/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	jwt "github.com/go-kratos/kratos/v2/middleware/auth/jwt"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	selector "github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/go-kratos/kratos/v2/transport/http"
	jwtv5 "github.com/golang-jwt/jwt/v5"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(c *conf.Server, ac *conf.Auth, dataLayer *data.Data, user *service.UserService, company *service.CompanyService, permission *service.PermissionService, casbinUc *biz.CasbinUsecase, logger log.Logger) *http.Server {
	var opts = []http.ServerOption{
		http.Filter(CORSFilter()),
		http.Middleware(
			recovery.Recovery(),
			selector.Server(
				jwt.Server(func(token *jwtv5.Token) (interface{}, error) {
					return []byte(ac.Key), nil
				}),
				casbinMiddleware.Casbin(casbinUc),
			).Match(func(ctx context.Context, operation string) bool {
				log.Infof("HTTP Operation: %s", operation)
				// Whitelist: Login and CreateUser don't require authentication
				// Note: /casbin, /graphql use HandleFunc and don't go through middleware
				if operation == "/api.auth.v1.User/Login" || operation == "/api.auth.v1.User/CreateUser" {
					return false
				}
				return true
			}).Build(),
		),
		http.ResponseEncoder(func(w http.ResponseWriter, r *http.Request, v interface{}) error {
			if v == nil {
				return nil
			}
			codec, _ := http.CodecForRequest(r, "Accept")

			// Unwrap if possible
			// Check if v is a pointer to a struct
			val := reflect.ValueOf(v)
			if val.Kind() == reflect.Ptr {
				val = val.Elem()
			}

			var data interface{} = v

			if val.Kind() == reflect.Struct {
				// Check if response has Total field (pagination response)
				if totalField := val.FieldByName("Total"); totalField.IsValid() {
					// Keep the entire response for pagination
					data = v
				} else if resultsField := val.FieldByName("Results"); resultsField.IsValid() {
					// Check for "Results" field (ListUserReply, ListCompanyReply without Total)
					data = resultsField.Interface()
				} else if userField := val.FieldByName("User"); userField.IsValid() {
					// Check for "User" field (GetUserReply, etc.)
					data = userField.Interface()
				} else if companyField := val.FieldByName("Company"); companyField.IsValid() {
					// Check for "Company" field (GetCompanyReply, etc.)
					data = companyField.Interface()
				}
			}

			w.Header().Set("Content-Type", "application/json")
			// Wrap response in Laravel style
			type response struct {
				Data interface{} `json:"data"`
			}
			resp := &response{
				Data: data,
			}
			out, err := codec.Marshal(resp)
			if err != nil {
				return err
			}
			_, err = w.Write(out)
			return err
		}),
	}
	if c.Http.Network != "" {
		opts = append(opts, http.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, http.Address(c.Http.Addr))
	}
	if c.Http.Timeout != nil {
		opts = append(opts, http.Timeout(c.Http.Timeout.AsDuration()))
	}
	srv := http.NewServer(opts...)

	// Register default index handler
	srv.HandleFunc("/", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		w.Write([]byte("hello world"))
	})

	// Register Casbin UI handler
	srv.HandleFunc("/casbin", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		_, filename, _, _ := runtime.Caller(0)
		root := filepath.Dir(filepath.Dir(filename))

		relativePath := "../web/casbin-ui.html"
		filePath := filepath.Join(root, relativePath)

		nethttp.ServeFile(w, r, filePath)
	})

	// Register GraphQL handlers
	// /query endpoint - requires JWT authentication
	gqlHandler := graphql.NewAuthHandler(dataLayer.EntClient(), ac.Key, casbinUc)
	srv.HandleFunc("/query", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		gqlHandler.ServeHTTP(w, r)
	})

	// /graphql playground - no auth required
	srv.HandleFunc("/graphql", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		graphql.NewPlaygroundHandler("GraphQL Playground", "/query").ServeHTTP(w, r)
	})

	authV1.RegisterUserHTTPServer(srv, user)
	authV1.RegisterPermissionHTTPServer(srv, permission)
	baseV1.RegisterCompanyHTTPServer(srv, company)
	return srv
}
