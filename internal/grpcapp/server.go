package grpcapp

import (
	sso "github.com/lavralex/sso/gen/ssov1"
	"github.com/lavralex/sso/internal/service"
)

// Server implements sso.AuthServer
type Server struct {
	sso.UnimplementedAuthServer
	accountRepo service.AccountRepository
	sessionRepo service.SessionRepository
	jwtSecret   string
}

// NewServer creates Server implementation with dependencies.
func NewServer(accountRepo service.AccountRepository, sessionRepo service.SessionRepository, jwtSecret string) *Server {
	return &Server{
		accountRepo: accountRepo,
		sessionRepo: sessionRepo,
		jwtSecret:   jwtSecret,
	}
}
