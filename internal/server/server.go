package server

import (
	"errors"
	"fmt"
	"io"

	pb "github.com/GeminiZA/Mimir/proto"
	"github.com/rs/zerolog"
)

type Server struct {
	pb.UnimplementedMimirServer
	logger zerolog.Logger
}

func NewServer(logger zerolog.Logger) *Server {
	s := Server{
		logger: logger.With().Str("service", "mimir_server").Logger(),
	}
	return &s
}

func (s *Server) RecordLogs(stream pb.Mimir_RecordLogsServer) error {
	for {
		log, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			s.logger.Info().Msg("End stream")
			return nil
		}
		msg := log.GetMessage()
		s.logger.Info().
			Str("client_id", fmt.Sprintf("%x", log.ClientID)).
			Str("timestamp", log.Timestamp.String()).
			Str("message", msg).Msg("Got log message")
	}
}
