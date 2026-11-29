package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httptransport "github.com/go-kit/kit/transport/http"
	"github.com/kkirshenko/DevopsLab6/internal/restaurant"
	"github.com/kkirshenko/DevopsLab6/internal/transport"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	var repo restaurant.Repository
	var closeRepo func()
	if os.Getenv("DB_HOST") != "" {
		pg, err := restaurant.NewPostgresRepository()
		if err != nil { log.Fatalf("connect PostgreSQL: %v", err) }
		repo = pg
		closeRepo = func() { _ = pg.Close() }
	} else {
		repo = restaurant.NewMemoryRepository()
		closeRepo = func() {}
	}
	defer closeRepo()

	svc := restaurant.NewService(repo)
	eps := transport.MakeEndpoints(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if checker, ok := repo.(interface{ Ping(context.Context) error }); ok {
			if err := checker.Ping(r.Context()); err != nil { http.Error(w, "database unavailable", http.StatusServiceUnavailable); return }
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.Handle("/restaurants", httptransport.NewServer(eps.Create, transport.DecodeCreateRequest, transport.EncodeResponse))
	mux.Handle("/restaurants/", httptransport.NewServer(eps.Router, transport.DecodePathRequest, transport.EncodeResponse))
	httpServer := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	grpcServer := grpc.NewServer()
	transport.RegisterRestaurantServer(grpcServer, transport.NewGRPCServer(eps))
	reflection.Register(grpcServer)

	errCh := make(chan error, 2)
	go func() { log.Println("HTTP listening on :8080"); errCh <- httpServer.ListenAndServe() }()
	go func() {
		l, err := net.Listen("tcp", ":9090")
		if err != nil { errCh <- err; return }
		log.Println("gRPC listening on :9090")
		errCh <- grpcServer.Serve(l)
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case sig := <-stop:
		log.Printf("shutdown: %s", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(ctx)
		grpcServer.GracefulStop()
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed { log.Fatal(err) }
	}
}
