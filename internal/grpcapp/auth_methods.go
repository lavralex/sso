package grpcapp

import (
	"context"
	"errors"
	"time"

	sso "github.com/lavralex/sso/gen/ssov1"
	"github.com/lavralex/sso/internal/domain"
	"github.com/lavralex/sso/internal/secret"
	"github.com/lavralex/sso/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

// Register creates a new account.
func (s *Server) Register(ctx context.Context, req *sso.RegisterRequest) (*sso.RegisterResponse, error) {
	account, err := service.Register(ctx, s.accountRepo, req.GetName(), req.GetEmail(), req.GetPassword())
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrIncorrectName), errors.Is(err, domain.ErrIncorrectEmail), errors.Is(err, domain.ErrIncorrectPasswordHash):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		case errors.Is(err, service.ErrEmailTaken):
			return nil, status.Error(codes.AlreadyExists, err.Error())
		default:
			return nil, status.Error(codes.Internal, "internal error")
		}
	}
	return &sso.RegisterResponse{UserId: account.ID.String()}, nil
}

// Login authenticates user and returns access and refresh tokens.
func (s *Server) Login(ctx context.Context, req *sso.LoginRequest) (*sso.TokenResponse, error) {
	accessToken, refreshToken, err := service.Login(
		ctx,
		s.accountRepo,
		s.sessionRepo,
		req.GetEmail(),
		req.GetPassword(),
		s.jwtSecret,
		time.Now(),
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			return nil, status.Error(codes.Unauthenticated, err.Error())
		default:
			return nil, status.Error(codes.Internal, "internal error")
		}
	}
	return &sso.TokenResponse{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

// RefreshTokens rotates refresh token and returns a new token pair.
func (s *Server) RefreshTokens(ctx context.Context, req *sso.RefreshToken) (*sso.TokenResponse, error) {
	accessToken, newRefreshToken, err := service.RefreshTokens(
		ctx,
		s.accountRepo,
		s.sessionRepo,
		req.GetRefreshToken(),
		s.jwtSecret,
		time.Now(),
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidRefreshToken):
			return nil, status.Error(codes.Unauthenticated, err.Error())
		default:
			return nil, status.Error(codes.Internal, "internal error")
		}
	}
	return &sso.TokenResponse{AccessToken: accessToken, RefreshToken: newRefreshToken}, nil
}

// Logout revokes session by refresh token.
func (s *Server) Logout(ctx context.Context, req *sso.RefreshToken) (*emptypb.Empty, error) {
	err := service.Logout(ctx, s.sessionRepo, req.GetRefreshToken(), time.Now())
	if err != nil {
		if errors.Is(err, service.ErrSessionNotFound) {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &emptypb.Empty{}, nil
}

// ValidateToken verifies access token and returns claims data.
func (s *Server) ValidateToken(_ context.Context, req *sso.AccessToken) (*sso.ValidateResponse, error) {
	token, err := secret.CheckJWT(req.GetAccessToken(), s.jwtSecret)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid access token")
	}
	claims, ok := token.Claims.(*secret.Claims)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "invalid access token")
	}
	return &sso.ValidateResponse{
		UserId:    claims.Subject,
		SessionId: claims.SessionID.String(),
		IsAdmin:   claims.IsAdmin,
		IsBanned:  claims.IsBanned,
	}, nil
}
