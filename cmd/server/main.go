package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/DekuMidBak/grpc-chat-service/internal/db"
	"github.com/DekuMidBak/grpc-chat-service/internal/repository"
	"github.com/DekuMidBak/grpc-chat-service/internal/service"
	grpcTransport "github.com/DekuMidBak/grpc-chat-service/internal/transport/grpc"
	"github.com/DekuMidBak/grpc-chat-service/proto"

	"google.golang.org/grpc"
)

func main() {
	pool := db.NewPostgresPool()
	repo := repository.NewMessageRepository(pool)
	svc := service.NewChatService(repo)
	chatServer := grpcTransport.NewChatServer(svc)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer() 
	proto.RegisterChatServiceServer(grpcServer, chatServer)

	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c
		log.Println("Stopping gRPC server...")
		grpcServer.GracefulStop()
	}()

	log.Println("gRPC server listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}