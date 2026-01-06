package server

import (
	"context"
	"encoding/json"
	nethttp "net/http"
	"os"
	netpath "path"
	"path/filepath"
	"strings"
	"time"

	"helloworld/internal/biz"
	"helloworld/internal/conf"
	"helloworld/internal/data"
	graphqlHandler "helloworld/internal/graphql/handler"
	casbinMiddleware "helloworld/internal/middleware"
	"helloworld/internal/pkg/http/response"
	"helloworld/internal/service"

	"slices"

	authV1 "helloworld/api/auth/v1"
	baseV1 "helloworld/api/base/v1"

	"github.com/go-kratos/kratos/v2/log"
	jwt "github.com/go-kratos/kratos/v2/middleware/auth/jwt"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	selector "github.com/go-kratos/kratos/v2/middleware/selector"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	jwtv5 "github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	"github.com/hibiken/asynq"
	"github.com/hibiken/asynqmon"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(c *conf.Server, ac *conf.Auth, dataLayer *data.Data, user *service.UserService, company *service.CompanyService, permission *service.PermissionService, task *service.TaskService, casbinUc *biz.CasbinUsecase, logger log.Logger) *kratoshttp.Server {
	var opts = []kratoshttp.ServerOption{
		kratoshttp.Filter(CORSFilter()),
		kratoshttp.Middleware(
			recovery.Recovery(),
			selector.Server(
				jwt.Server(func(token *jwtv5.Token) (any, error) {
					return []byte(ac.Key), nil
				}),
				casbinMiddleware.Casbin(casbinUc),
			).Match(func(ctx context.Context, operation string) bool {
				log.Infof("HTTP Operation: %s", operation)
				// Check if operation is in whitelist
				return !slices.Contains(ac.Whitelist, operation)
			}).Build(),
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

	// Register default index handler
	srv.HandleFunc("/", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		w.Write([]byte("hello world"))
	})

	// Register health check endpoint
	srv.HandleFunc("/health", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		healthResponse := map[string]any{
			"status":    "healthy",
			"service":   "helloworld",
			"timestamp": time.Now().Unix(),
		}
		resp := response.Success(healthResponse)
		w.Header().Set("Content-Type", "application/json")
		if jsonData, err := json.Marshal(resp); err == nil {
			w.Write(jsonData)
		} else {
			w.Write([]byte(`{"code":200,"message":"success","data":{"status":"healthy"}}`))
		}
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
	srv.HandleFunc("/users/export", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		user.ExportUsers(w, r)
	})
	srv.HandleFunc("/asynq/trigger", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		task.TriggerDefaultTask(w, r)
	})
	srv.HandleFunc("/asynq/critical", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		task.TriggerCriticalTask(w, r)
	})
	srv.HandleFunc("/asynq/low", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		task.TriggerLowTask(w, r)
	})
	srv.HandleFunc("/asynq/search", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		task.SearchAsynqTasks(w, r)
	})
	srv.HandleFunc("/asynq/search_ui", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		nethttp.ServeFile(w, r, "web/asynq_search.html")
	})

	// Register Asynqmon UI
	h := asynqmon.New(asynqmon.Options{
		RootPath: "/asynqmon",
		RedisConnOpt: asynq.RedisClientOpt{
			Addr: dataLayer.RedisAddr(),
		},
		PayloadFormatter: asynqmon.PayloadFormatterFunc(func(taskType string, payload []byte) string {
			return string(payload)
		}),
	})
	srv.HandlePrefix("/asynqmon/", h)

	return srv
}
