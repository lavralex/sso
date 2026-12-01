// Command sso runs the gRPC authorization server.
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	sso "github.com/lavralex/sso/gen/ssov1"
	"github.com/lavralex/sso/internal/config"
	grpcapp "github.com/lavralex/sso/internal/grpcapp"
	"github.com/lavralex/sso/internal/storage/postgres"
	"google.golang.org/grpc"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	defer pool.Close()
	accountRepo := postgres.NewAccountRepo(pool)
	sessionRepo := postgres.NewSessionRepo(pool)
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.ServerPort))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	interceptor := grpcapp.NewAuthInterceptor(cfg.ServiceToken)
	grpcServer := grpc.NewServer(grpc.ChainUnaryInterceptor(interceptor))
	sso.RegisterAuthServer(grpcServer, grpcapp.NewServer(accountRepo, sessionRepo, cfg.JWTSecret))
	log.Printf("server listening on http://localhost:%s/", cfg.ServerPort)
	go func() {
		if err := grpcServer.Serve(listener); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("shutting down")
	grpcServer.GracefulStop()
}
