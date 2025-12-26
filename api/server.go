package api

// Server hosts both gRPC and HTTP (health/REST) endpoints.
import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"google.golang.org/grpc"
)

// Server exposes both gRPC and lightweight HTTP endpoints (health, readiness).
type Server struct {
	GRPCAddr string
	HTTPAddr string

	grpcServer *grpc.Server
	httpMux    *http.ServeMux
}

func NewServer(grpcAddr, httpAddr string) *Server {
	return &Server{
		GRPCAddr:   grpcAddr,
		HTTPAddr:   httpAddr,
		grpcServer: grpc.NewServer(),
		httpMux:    http.NewServeMux(),
	}
}

// GRPC returns the underlying grpc.Server to allow service registration.
func (s *Server) GRPC() *grpc.Server {
	return s.grpcServer
}

// Mux exposes the HTTP mux for adding extra endpoints.
func (s *Server) Mux() *http.ServeMux {
	return s.httpMux
}

// Start boots gRPC and HTTP listeners. Register gRPC services before calling.
func (s *Server) Start(ctx context.Context) error {
	lis, err := net.Listen("tcp", s.GRPCAddr)
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}

	// gRPC server
	go func() {
		if err := s.grpcServer.Serve(lis); err != nil && err != grpc.ErrServerStopped {
			log.Printf("grpc server error: %v", err)
		}
	}()

	// HTTP server for basic health/readiness; expand with REST if desired.
	srv := &http.Server{
		Addr:    s.HTTPAddr,
		Handler: s.routes(),
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		s.grpcServer.GracefulStop()
	}()

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("http server: %w", err)
	}

	return nil
}

func (s *Server) routes() http.Handler {
	mux := s.httpMux
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}

