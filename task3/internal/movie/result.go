package movie

type MovieError struct {
	ID      int    `json:"id"`
	Message string `json:"message"`
}

type LoadResult struct {
	Movies []Movie      `json:"movies"`
	Errors []MovieError `json:"errors"`
}
