package grpcapi

import (
	"context"
	"errors"
	"fmt"

	"github.com/RomanLevashev/go-course/task3/internal/grpcapi/pb"
	"github.com/RomanLevashev/go-course/task3/internal/movie"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedMovieServiceServer

	service *movie.Service
}

var _ pb.MovieServiceServer = (*Server)(nil)

func NewServer(service *movie.Service) *Server {
	return &Server{
		service: service,
	}
}

func (s *Server) LoadMovies(
	ctx context.Context,
	req *pb.LoadMoviesRequest,
) (*pb.LoadMoviesResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request must be not nil",
		)
	}

	from := req.GetFrom()
	to := req.GetTo()

	if int64(int(from)) != from || int64(int(to)) != to {
		return nil, status.Error(
			codes.InvalidArgument,
			"movie range exceeds supported integer limits",
		)
	}

	result, err := s.service.LoadMovies(ctx, int(from), int(to))

	if err != nil {
		return nil, toGRPCError(err)
	}

	response := &pb.LoadMoviesResponse{
		Movies: make([]*pb.Movie, 0, len(result.Movies)),
		Errors: make([]*pb.MovieError, 0, len(result.Errors)),
	}

	for _, m := range result.Movies {
		response.Movies = append(
			response.Movies,
			toProtoMovie(m),
		)
	}

	for _, movieErr := range result.Errors {
		response.Errors = append(
			response.Errors,
			&pb.MovieError{
				Id:      int64(movieErr.ID),
				Message: movieErr.Message,
			},
		)
	}

	if len(response.Movies) == 0 && len(response.Errors) > 0 {
		firstErr := response.Errors[0]

		return nil, status.Errorf(
			codes.Unavailable,
			"failed to load movies [%d, %d]: %d errors, first error for movie %d: %s",
			from,
			to,
			len(response.Errors),
			firstErr.Id,
			firstErr.Message,
		)
	}

	return response, nil

}

func (s *Server) GetLastMovie(
	ctx context.Context,
	req *pb.GetLastMovieRequest,
) (*pb.Movie, error) {
	lastMovie, err := s.service.GetLastMovie(ctx)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return toProtoMovie(lastMovie), nil
}

func toProtoMovie(m movie.Movie) *pb.Movie {
	return &pb.Movie{
		Id:       int64(m.ID),
		Title:    m.Title,
		Year:     m.Year,
		Director: m.Director,
	}
}

func toGRPCError(err error) error {
	switch {
	case errors.Is(err, movie.ErrInvalidRange):
		return status.Error(
			codes.InvalidArgument,
			err.Error(),
		)

	case errors.Is(err, movie.ErrMovieNotFound):
		return status.Error(
			codes.NotFound,
			err.Error(),
		)

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(
			codes.DeadlineExceeded,
			"movie request deadline exceeded",
		)

	case errors.Is(err, context.Canceled):
		return status.Error(
			codes.Canceled,
			"movie request canceled",
		)

	default:
		return status.Error(
			codes.Unavailable,
			fmt.Sprintf("movie stand unavaliable: %v", err),
		)
	}
}
