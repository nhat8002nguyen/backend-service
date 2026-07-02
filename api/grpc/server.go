package grpc

import (
	"fmt"
	"net"

	"backend-service/api/grpc/pb"
	"backend-service/internal/config"
	grpcService "backend-service/internal/grpc"
	"backend-service/internal/repository"
	"backend-service/pkg/logger"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type Server struct {
	config   *config.Config
	server   *grpc.Server
	listener net.Listener
}

func NewServer(cfg *config.Config, userRepo repository.UserRepository) (*Server, error) {
	listener, err := net.Listen("tcp", ":"+cfg.Server.GRPCPort)
	if err != nil {
		return nil, fmt.Errorf("failed to listen on port %s: %w", cfg.Server.GRPCPort, err)
	}

	grpcServer := grpc.NewServer()

	userService := grpcService.NewUserService(userRepo)
	pb.RegisterUserServiceServer(grpcServer, userService)

	reflection.Register(grpcServer)

	return &Server{
		config:   cfg,
		server:   grpcServer,
		listener: listener,
	}, nil
}

func (s *Server) Start() error {
	logger.GetLogger().WithField("port", s.config.Server.GRPCPort).Info("Starting gRPC server")
	return s.server.Serve(s.listener)
}

func (s *Server) Stop() {
	logger.GetLogger().Info("Stopping gRPC server")
	s.server.GracefulStop()
}
