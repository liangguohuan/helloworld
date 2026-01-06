package service

import (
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
	"helloworld/internal/pkg/http/response"

	"github.com/go-kratos/kratos/v2/log"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type WebService struct {
	ac       *conf.Auth
	data     *data.Data
	casbinUc *biz.CasbinUsecase
	log      *log.Helper
}

func NewWebService(ac *conf.Auth, dataLayer *data.Data, casbinUc *biz.CasbinUsecase, logger log.Logger) *WebService {
	return &WebService{
		ac:       ac,
		data:     dataLayer,
		casbinUc: casbinUc,
		log:      log.NewHelper(logger),
	}
}

func (s *WebService) IndexHandler(w nethttp.ResponseWriter, r *nethttp.Request) {
	w.Write([]byte("hello world"))
}

func (s *WebService) HealthHandler(w nethttp.ResponseWriter, r *nethttp.Request) {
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
}

func (s *WebService) CasbinUIHandler(w nethttp.ResponseWriter, r *nethttp.Request) {
	nethttp.ServeFile(w, r, "web/casbin-ui.html")
}

func (s *WebService) AdminUIHandler(w nethttp.ResponseWriter, r *nethttp.Request) {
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
}

func (s *WebService) GraphQLHandler(w nethttp.ResponseWriter, r *nethttp.Request) {
	gqlHandler := graphqlHandler.NewAuthHandler(s.data.EntClient(), s.ac.Key, s.casbinUc)
	gqlHandler.ServeHTTP(w, r)
}

func (s *WebService) GraphQLPlaygroundHandler(w nethttp.ResponseWriter, r *nethttp.Request) {
	graphqlHandler.NewPlaygroundHandler("GraphQL Playground", "/query").ServeHTTP(w, r)
}

func RegisterWebHTTPServer(s *kratoshttp.Server, srv *WebService) {
	s.HandleFunc("/", srv.IndexHandler)
	s.HandleFunc("/health", srv.HealthHandler)
	s.HandleFunc("/casbin", srv.CasbinUIHandler)
	s.HandleFunc("/admin{path:.*}", srv.AdminUIHandler)
	s.HandleFunc("/query", srv.GraphQLHandler)
	s.HandleFunc("/graphql", srv.GraphQLPlaygroundHandler)
	s.Handle("/metrics", promhttp.Handler())
}
