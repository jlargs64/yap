// Package server facilitates the creation and management of yap API REST servers
package server

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/go-chi/chi/v5"
)

type Server struct {
	port      string
	env       string
	jwtSecret string
	dbURL     string
}

const (
	defaultPort      = "8080"
	defaultEnv       = "dev"
	defaultDBURL     = "postgres://postgres:password@localhost:5432/yap?sslmode=disable"
	defaultJWTSecret = "changeme!"
)

// New creates a new instance of a yap API server
func New(options ...func(*Server)) *Server {
	// Create a default server
	server := &Server{
		port:      defaultPort,
		env:       defaultEnv,
		jwtSecret: defaultJWTSecret,
		dbURL:     defaultDBURL,
	}

	// Apply functional options to server for any custom changes
	for _, opt := range options {
		opt(server)
	}

	return server
}

// Start starts the API server
func (s *Server) Start() {
	r := chi.NewRouter()

	log.Info("Server running on", "port", s.port)

	// TODO: add func for mounting routes more cleanly

	if err := http.ListenAndServe(":"+s.port, r); err != nil {
		log.Fatal("there was a problem starting the http server for yap:", "err", err)
	}
}

// WithPort defines a custom port on the yap server
func WithPort(port string) func(*Server) {
	p := port
	if len(port) == 0 {
		p = defaultPort
	}
	_, err := strconv.Atoi(p)
	if err != nil {
		log.Fatal("could not specify a port for the server:", "err", err)
	}
	return func(s *Server) {
		s.port = p
	}
}

// WithEnv defines the env on the yap server
func WithEnv(env string) func(*Server) {
	e := strings.ToLower(env)
	if len(env) == 0 {
		e = defaultEnv
	}
	if e != "dev" && e != "prod" {
		e = defaultEnv
	}
	return func(s *Server) {
		s.env = e
	}
}
