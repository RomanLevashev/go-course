package movie

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strings"
	"time"
)

var ErrMovieNotFound = errors.New("movie not found")

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) FetchMovie(ctx context.Context, id int) (Movie, error) {
	if id <= 0 {
		return Movie{}, fmt.Errorf("Invalid movie id: %d", id)
	}

	url := fmt.Sprintf(
		"%s/%d/info.0.json",
		strings.TrimRight(c.baseURL, "/"),
		id,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Movie{}, fmt.Errorf("create request %d: %w", id, err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Movie{}, fmt.Errorf("fetch movie %d: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return Movie{}, fmt.Errorf("movie %d: %w", id, ErrMovieNotFound)
	}

	if resp.StatusCode != http.StatusOK {
		return Movie{}, fmt.Errorf(
			"fetch movie %d: unexpected status %d",
			id,
			resp.StatusCode,
		)
	}

	contentType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		return Movie{}, fmt.Errorf(
			"movie %d: unexepected content type %q",
			id,
			resp.Header.Get("Content-Type"),
		)
	}

	var data struct {
		Title    *string `json:"title"`
		Year     *int32  `json:"year"`
		Director *string `json:"director"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return Movie{}, fmt.Errorf("decode movie %d: %w", id, err)
	}

	if data.Title == nil || data.Year == nil || data.Director == nil {
		return Movie{}, fmt.Errorf("movie %d: missing required fields", id)
	}

	return Movie{
		ID:       id,
		Title:    *data.Title,
		Year:     *data.Year,
		Director: *data.Director,
	}, nil
}
