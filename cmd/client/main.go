package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "github.com/GeminiZA/Mimir/proto"
	"github.com/goforj/godump"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func main() {
	fmt.Print("Starting client...\n")
	conn, err := grpc.NewClient("localhost:8000", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to gRPC server: %v", err)
	}
	defer conn.Close()
	client := pb.NewMimirClient(conn)

	ctx := context.Background()
	stream, err := client.RecordLogs(ctx)
	if err != nil {
		log.Fatalf("failed to open stream: %v", err)
	}
	clientID := []byte{
		0xDE,
		0xAD,
		0xBE,
		0xEF,
	}
	for i := range 10 {
		msg := pb.Log{
			ClientID:  clientID,
			Timestamp: timestamppb.New(time.Now()),
			Message:   fmt.Sprintf("Message %d", i),
		}
		err := stream.Send(&msg)
		if err != nil {
			log.Fatalf("failed to send log: %v", err)
		}
		fmt.Printf("sent message %d : %s\n", i, godump.DumpJSONStr(msg))
	}
	_, err = stream.CloseAndRecv()
	if err != nil {
		fmt.Printf("got response err: %v", err)
	}
}
