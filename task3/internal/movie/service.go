package movie

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
)

type Service struct {
	client *Client
}

type fetchResult struct {
	id    int
	movie Movie
	err   error
}

var ErrInvalidRange = errors.New("invalid movie range")

func NewService(client *Client) *Service {
	return &Service{
		client: client,
	}
}

func (s *Service) LoadMovies(
	ctx context.Context,
	from, to int,
) (LoadResult, error) {
	if from <= 0 || to < from {
		return LoadResult{}, fmt.Errorf(
			"%w: from=%d, to=%d",
			ErrInvalidRange,
			from,
			to,
		)
	}

	const workers = 10

	jobs := make(chan int)
	results := make(chan fetchResult)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for id := range jobs {
				movie, err := s.client.FetchMovie(ctx, id)

				select {
				case results <- fetchResult{
					id:    id,
					movie: movie,
					err:   err,
				}:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	go func() {
		defer close(jobs)

		for id := from; id <= to && id >= from; id++ {
			select {
			case jobs <- id:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	result := LoadResult{
		Movies: make([]Movie, 0),
		Errors: make([]MovieError, 0),
	}

	for r := range results {
		if r.err != nil {
			result.Errors = append(result.Errors, MovieError{
				ID:      r.id,
				Message: r.err.Error(),
			})
			continue
		}

		result.Movies = append(result.Movies, r.movie)
	}

	sort.Slice(result.Movies, func(i, j int) bool {
		return result.Movies[i].ID < result.Movies[j].ID
	})

	sort.Slice(result.Errors, func(i, j int) bool {
		return result.Errors[i].ID < result.Errors[j].ID
	})

	if err := ctx.Err(); err != nil {
		return result, err
	}

	return result, nil
}

func (s *Service) GetLastMovie(ctx context.Context) (Movie, error) {
	lastMovie, err := s.client.FetchMovie(ctx, 1)

	if err != nil {
		return Movie{}, fmt.Errorf("fetch first movie: %w", err)
	}

	low, high := 1, 2

	for {
		movie, err := s.client.FetchMovie(ctx, high)

		if errors.Is(err, ErrMovieNotFound) {
			break
		}

		if err != nil {
			return Movie{}, fmt.Errorf("prove movie %d: %w", high, err)
		}

		lastMovie = movie
		low = high
		high *= 2
	}

	for high-low > 1 {
		mid := low + (high-low)/2

		movie, err := s.client.FetchMovie(ctx, mid)

		if errors.Is(err, ErrMovieNotFound) {
			high = mid
			continue
		}

		if err != nil {
			return Movie{}, fmt.Errorf("probe movie %d: %w", mid, err)
		}

		low = mid
		lastMovie = movie
	}

	return lastMovie, nil
}
