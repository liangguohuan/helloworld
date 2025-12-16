package server

import (
	"context"
	nethttp "net/http"
	"os"
	netpath "path"
	"path/filepath"
	"reflect"
	"strings"

	authV1 "helloworld/api/auth/v1"
	baseV1 "helloworld/api/base/v1"
	"helloworld/internal/biz"
	"helloworld/internal/conf"
	"helloworld/internal/data"
	graphqlHandler "helloworld/internal/graphql/handler"
	casbinMiddleware "helloworld/internal/middleware"
	"helloworld/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	jwt "github.com/go-kratos/kratos/v2/middleware/auth/jwt"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	selector "github.com/go-kratos/kratos/v2/middleware/selector"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	jwtv5 "github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(c *conf.Server, ac *conf.Auth, dataLayer *data.Data, user *service.UserService, company *service.CompanyService, permission *service.PermissionService, casbinUc *biz.CasbinUsecase, logger log.Logger) *kratoshttp.Server {
	var opts = []kratoshttp.ServerOption{
		kratoshttp.Filter(CORSFilter()),
		kratoshttp.Middleware(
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
		kratoshttp.ResponseEncoder(func(w kratoshttp.ResponseWriter, r *kratoshttp.Request, v interface{}) error {
			if v == nil {
				return nil
			}
			codec, _ := kratoshttp.CodecForRequest(r, "Accept")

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
		opts = append(opts, kratoshttp.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, kratoshttp.Address(c.Http.Addr))
	}
	if c.Http.Timeout != nil {
		opts = append(opts, kratoshttp.Timeout(c.Http.Timeout.AsDuration()))
	}
	srv := kratoshttp.NewServer(opts...)

	// Register default index handler
	srv.HandleFunc("/", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		w.Write([]byte("hello world"))
	})

	// Register static file routes
	// Casbin UI (not a SPA)
	srv.HandleFunc("/casbin", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		nethttp.ServeFile(w, r, "web/casbin-ui.html")
	})

	// Admin UI (SPA)
	srv.HandleFunc("/admin{path:.*}", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		vars := mux.Vars(r)
		path := vars["path"]

		// If path is empty or just a slash, it's the root of the admin app
		if path == "" || path == "/" {
			nethttp.ServeFile(w, r, "web/admin/index.html")
			return
		}

		// Sanitize path to prevent directory traversal
		cleanPath := netpath.Clean(strings.TrimPrefix(path, "/"))

		// Try to serve a static file
		staticFilePath := filepath.Join("web/admin", cleanPath)
		if _, err := os.Stat(staticFilePath); err == nil {
			nethttp.ServeFile(w, r, staticFilePath)
			return
		}

		// If file not found, fallback to index.html for SPA routing
		nethttp.ServeFile(w, r, "web/admin/index.html")
	})

	// Register GraphQL handlers
	// /query endpoint - requires JWT authentication
	gqlHandler := graphqlHandler.NewAuthHandler(dataLayer.EntClient(), ac.Key, casbinUc)
	srv.HandleFunc("/query", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		gqlHandler.ServeHTTP(w, r)
	})

	// /graphql playground - no auth required
	srv.HandleFunc("/graphql", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		graphqlHandler.NewPlaygroundHandler("GraphQL Playground", "/query").ServeHTTP(w, r)
	})

	authV1.RegisterUserHTTPServer(srv, user)
	authV1.RegisterPermissionHTTPServer(srv, permission)
	baseV1.RegisterCompanyHTTPServer(srv, company)
	return srv
}
