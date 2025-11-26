package main

import (
	"context"
	"log"
	"log/slog"
	"net"

	grpcstreaming "github.com/firman-alam/grpc-streaming"
	"github.com/firman-alam/grpc-streaming/notificationservice"
	"github.com/firman-alam/grpc-streaming/notificationservice/notificationproto"
	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", notificationservice.Address)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	var opts []grpc.ServerOption

	grpcServer := grpc.NewServer(opts...)

	ctx := context.Background()
	redisClient := grpcstreaming.NewRedisClient(ctx)
	handler := notificationservice.NewHandler(redisClient)
	notificationproto.RegisterNotificationServiceServer(grpcServer, handler)

	slog.Info("listening on " + notificationservice.Address)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
