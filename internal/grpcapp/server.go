package grpcapp

import "github.com/lavralex/sso/gen/ssov1"

type Server struct{
	sso.UnimplementedAuthServer
}