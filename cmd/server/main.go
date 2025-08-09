package main

import (
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/saipulimdn/go-grpc/internal/config"
	grpcHandler "github.com/saipulimdn/go-grpc/internal/delivery/grpc"
	"github.com/saipulimdn/go-grpc/internal/repository"
	"github.com/saipulimdn/go-grpc/internal/usecase"
	pb "github.com/saipulimdn/go-grpc/proto"
)

func main() {
	cfg := config.Load()

	userRepo := repository.NewMemoryUserRepository()
	userUsecase := usecase.NewUserUsecase(userRepo)
	userHandler := grpcHandler.NewUserHandler(userUsecase)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.Port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterUserServiceServer(s, userHandler)
	reflection.Register(s)

	log.Printf("gRPC server listening on port %d", cfg.Server.Port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
