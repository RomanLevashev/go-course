package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/RomanLevashev/go-course/task3/internal/grpcapi"
	"github.com/RomanLevashev/go-course/task3/internal/grpcapi/pb"
	"github.com/RomanLevashev/go-course/task3/internal/httpapi"
	"github.com/RomanLevashev/go-course/task3/internal/movie"

	"google.golang.org/grpc"
)

func main() {
	baseURL := getEnv("MOVIE_BASE_URL", "https://homeworksite.site")
	httpAddr := getEnv("HTTP_ADDR", ":8080")
	grpcAddr := getEnv("GRPC_ADDR", ":9090")

	client := movie.NewClient(baseURL, 5*time.Second)
	movieService := movie.NewService(client)

	httpServer := &http.Server{
		Addr:              httpAddr,
		Handler:           httpapi.NewRouter(movieService),
		ReadHeaderTimeout: 5 * time.Second,
	}

	grpcListener, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("gRPC listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterMovieServiceServer(
		grpcServer,
		grpcapi.NewServer(movieService),
	)

	go func() {
		log.Printf("gRPC server listening on %s", grpcAddr)

		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Fatalf("gRPC server: %v", err)
		}
	}()

	log.Printf("HTTP server listening on %s", httpAddr)

	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatalf("HTTP server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultValue
}
