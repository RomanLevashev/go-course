package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/RomanLevashev/go-course/task3/internal/movie"
)

type Handler struct {
	service *movie.Service
}

func NewHandler(service *movie.Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) LoadMovies(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query()

	fromValues := query["from"]
	toValues := query["to"]

	if len(fromValues) != 1 || len(toValues) != 1 {
		http.Error(w, "from and to must be specified once", http.StatusBadRequest)
		return
	}

	from, err := strconv.Atoi(fromValues[0])
	if err != nil {
		http.Error(w, "invalid from parameter", http.StatusBadRequest)
		return
	}

	to, err := strconv.Atoi(toValues[0])
	if err != nil {
		http.Error(w, "invalid to parameter", http.StatusBadRequest)
		return
	}

	result, err := h.service.LoadMovies(r.Context(), from, to)

	if err != nil {
		switch {
		case errors.Is(err, movie.ErrInvalidRange):
			http.Error(w, err.Error(), http.StatusBadRequest)

		case errors.Is(err, context.DeadlineExceeded):
			http.Error(w, err.Error(), http.StatusGatewayTimeout)

		case errors.Is(err, context.Canceled):
			http.Error(w, err.Error(), http.StatusRequestTimeout)

		default:
			http.Error(w, err.Error(), http.StatusBadGateway)
		}

		return
	}

	if len(result.Errors) == 0 {
		writeJSON(w, http.StatusOK, result.Movies)
		return
	}

	if len(result.Movies) == 0 {
		writeJSON(w, http.StatusBadGateway, result)
		return
	}

	writeJSON(w, http.StatusMultiStatus, result)
}

func (h *Handler) GetLastMovie(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	lastMovie, err := h.service.GetLastMovie(r.Context())

	if err != nil {
		switch {
		case errors.Is(err, movie.ErrMovieNotFound):
			http.Error(w, "no movies found", http.StatusNotFound)

		case errors.Is(err, context.DeadlineExceeded):
			http.Error(w, err.Error(), http.StatusGatewayTimeout)

		case errors.Is(err, context.Canceled):
			http.Error(w, err.Error(), http.StatusRequestTimeout)

		default:
			http.Error(w, err.Error(), http.StatusBadGateway)
		}

		return
	}

	writeJSON(w, http.StatusOK, lastMovie)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	_, _ = w.Write(append(body, '\n'))
}
