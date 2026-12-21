package httpapi

import (
	_ "embed"
	"net/http"

	"github.com/RomanLevashev/go-course/task3/internal/movie"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

//go:embed openapi.yaml
var openAPISpec []byte

func NewRouter(service *movie.Service) http.Handler {
	handler := NewHandler(service)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /load-movies", handler.LoadMovies)
	mux.HandleFunc("GET /last-movie", handler.GetLastMovie)

	mux.HandleFunc("GET /swagger/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		_, _ = w.Write(openAPISpec)
	})

	mux.Handle(
		"GET /swagger/",
		httpSwagger.Handler(
			httpSwagger.URL("/swagger/openapi.yaml"),
		),
	)

	return mux
}
