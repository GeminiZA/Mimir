package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/GeminiZA/Mimir/internal/logging"
	"github.com/GeminiZA/Mimir/internal/server"
	pb "github.com/GeminiZA/Mimir/proto"
	"google.golang.org/grpc"
)

func main() {
	logger, err := logging.New(logging.Config{
		ConsoleOutput: true,
		FileOutput:    false,
		LogLevel:      "debug",
		PrettyPrint:   true,
		Caller:        true,
	})
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}

	listen, err := net.Listen("tcp", "0.0.0.0:8000")
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to listen on port 8000")
	}

	mimir := server.NewServer(logger)
	logger.Info().Msg("Mimir server created")

	grpcServer := grpc.NewServer()
	pb.RegisterMimirServer(grpcServer, mimir)

	go func() {
		err = grpcServer.Serve(listen)
		logger.Fatal().Err(err).Msg("failed to start gRPC server")
	}()

	logger.Info().Msg("gRPC server started")
	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Kill, syscall.SIGTERM)
	defer stop()

	<-shutdownCtx.Done()

	logger.Info().Msg("Quitting")
}
