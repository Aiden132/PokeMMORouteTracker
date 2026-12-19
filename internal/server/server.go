package server

import (
	"log/slog"
	"net/http"
	"strconv"
)

type Server struct {
	Logger *slog.Logger
	HTTP   *http.Server
}

func New(port int, logger *slog.Logger) *Server {

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)

		if _, err := w.Write([]byte("OK")); err != nil {
			logger.Error("Failed to write health response", "error", err)
		}
	})

	httpServer := &http.Server{
		Addr:    ":" + strconv.Itoa(port),
		Handler: mux,
	}

	return &Server{
		Logger: logger,
		HTTP:   httpServer,
	}
}

func (s *Server) Start() error {
	s.Logger.Info("Starting HTTP server", "address", s.HTTP.Addr)

	if err := s.HTTP.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}
