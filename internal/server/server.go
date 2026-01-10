// Package server facilitate the creation and management of yap API REST servers
package server

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jlargs64/yap/internal/database"
	"github.com/jlargs64/yap/internal/handlers"
	"github.com/jlargs64/yap/internal/routes"
)

type Server struct {
	Port      string
	Env       string
	jwtSecret string
	dbURL     string
	db        *database.Queries
}

const (
	defaultPort      = "8080"
	defaultEnv       = "dev"
	defaultDBURL     = "postgres://postgres:password@localhost:5432/yap?sslmode=disable"
	defaultJWTSecret = "changeme!"
	DevEnv           = "dev"
	ProdEnv          = "prod"
)

// New creates a new instance of a yap API server
func New(options ...func(*Server)) (*Server, error) {
	// Create a default server
	server := &Server{
		Port:      defaultPort,
		Env:       defaultEnv,
		jwtSecret: defaultJWTSecret,
		dbURL:     defaultDBURL,
	}

	// Apply functional options to server for any custom changes
	for _, opt := range options {
		opt(server)
	}

	// Establish DB connection
	db, err := sql.Open("postgres", server.dbURL)
	if err != nil {
		return &Server{}, fmt.Errorf("could not open db connection: %w", err)
	}
	server.db = database.New(db)

	return server, nil
}

// Start starts the API server
func (s *Server) Start() {
	r := chi.NewRouter()

	// Use middlewares
	r.Use(middleware.Heartbeat("/"))
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Mount routes
	r.Mount("/api/v1", v1Router(s))

	log.Info("Server running on", "port", s.Port)

	if err := http.ListenAndServe(":"+s.Port, r); err != nil {
		log.Fatal("there was a problem starting the http server for yap:", "err", err)
	}
}

// WithPort defines a custom port on the yap server
func WithPort(port string) func(*Server) {
	p := port
	if len(port) == 0 {
		log.Warn("port specified was empty, using default port", "defaultPort", defaultPort)
		p = defaultPort
	}
	_, err := strconv.Atoi(p)
	if err != nil {
		log.Warn("could not specify a port for the server:", "err", err, "using default port", "defaultPort", defaultPort)
		p = defaultPort
	}
	return func(s *Server) {
		s.Port = p
	}
}

// WithEnv defines the env on the yap server
func WithEnv(env string) func(*Server) {
	e := strings.ToLower(env)
	if len(env) == 0 {
		log.Warn("could not specify the env for the server:", "using default env", "defaultEnv", defaultEnv)
		e = defaultEnv
	}
	if e != DevEnv && e != ProdEnv {
		log.Warn("an invalid env choice was provided", "env", env, "using default env", "defaultEnv", defaultEnv)
		e = defaultEnv
	}
	return func(s *Server) {
		s.Env = e
	}
}

// WithJWTSecret defines the JWT secret on the yap server
func WithJWTSecret(secret string) func(*Server) {
	sec := secret
	if len(sec) == 0 {
		log.Warn("could not specify the jwt secret for the server:", "using default secret", "defaultSecret", defaultJWTSecret)
		sec = defaultJWTSecret
	}
	return func(s *Server) {
		s.jwtSecret = sec
	}
}

// WithDBURL defines the db url on the yap server
func WithDBURL(dbURL string) func(*Server) {
	d := dbURL
	if len(d) == 0 {
		log.Warn("could not specify the db url for the server:", "using default db url", "defaultDBURL", defaultDBURL)
		d = defaultDBURL
	}
	return func(s *Server) {
		s.dbURL = d
	}
}

// v1Router mounts the routes of the v1 version of the API
func v1Router(s *Server) http.Handler {
	r := chi.NewRouter()
	// Mount health check route
	routes.Health(r)

	// Mount users
	userHandler := handlers.NewUserHandler(
		s.db,
		s.jwtSecret)
	routes.MountUserRouter(r, userHandler)
	return r
}
