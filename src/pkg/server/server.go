package server

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
)

type Server struct {
	mux         *http.ServeMux
	log         *slog.Logger
	middlewares []Middleware
}

func NewServer() *Server {
	return &Server{mux: http.NewServeMux()}
}
func (s *Server) Run(config *ServerConfig) {
	if config == nil {
		config = NewServerConfig("localhost", "9876")
	}
	// http.Handler ->
	//  ServeHTTP(ResponseWriter, *Request)

	slog.Info(fmt.Sprintf("Server starting in %s ....", config.GetUrl()))
	log.Fatal(http.ListenAndServe(config.GetUrl(), s.mux))
}

// After SetMiddleware
func (s *Server) AddEndpoint(e Endpoint) *Server {
	if e.Path == "" {
		panic(fmt.Errorf("Endpoint path must not be empty!"))
	}
	for _, m := range s.middlewares {
		e.Handler = m(e.Handler)
	}
	s.mux.HandleFunc(fmt.Sprintf("%s %s/", e.Method, e.Path), e.Handler)
	s.mux.HandleFunc(fmt.Sprintf("%s %s", e.Method, e.Path), e.Handler)
	return s
}

// Must be first!
func (s *Server) SetMiddleware(m Middleware) *Server {
	s.middlewares = append(s.middlewares, m)
	return s
}

func (s *Server) Get() {
	return
}
func (s *Server) Put() {
	return
}
func (s *Server) Post() {
	return
}
func (s *Server) Patch() {
	return
}
func (s *Server) Delete() {
	return
}
