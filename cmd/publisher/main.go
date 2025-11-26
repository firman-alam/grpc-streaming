package main

import (
	"context"
	"fmt"
	"log"
	"time"

	grpcstreaming "github.com/firman-alam/grpc-streaming"
)

func main() {
	ctx := context.Background()
	redisClient := grpcstreaming.NewRedisClient(ctx)
	channelName := fmt.Sprintf("notifications/%s", "123")

	ticker := time.NewTicker(time.Second * 5)
	for {
		select {
		case <-ctx.Done():
			log.Println("shutting down")
		case t := <-ticker.C:
			if cmd := redisClient.Publish(ctx, channelName, fmt.Sprintf("New notification %s", t.String())); cmd.Err() != nil {
				panic(cmd.Err())
			}
		}
	}

}
