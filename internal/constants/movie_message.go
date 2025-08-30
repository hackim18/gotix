package constants

const (
	MoviesFetched      = "Movies fetched successfully"
	MovieFetched       = "Movie fetched successfully"
	MovieCreated       = "Movie created successfully"
	MovieUpdated       = "Movie updated successfully"
	MovieDeleted       = "Movie deleted successfully"
	MovieReportSuccess = "Movie report fetched successfully"
)

const (
	ErrGetMovies          = "Failed to get movies"
	ErrNoMoviesFound      = "No movies found"
	ErrGetMovieByID       = "Failed to get movie by ID"
	ErrMovieNotFound      = "Movie not found"
	ErrCreateMovie        = "Failed to create movie"
	ErrUpdateMovie        = "Failed to update movie"
	ErrDeleteMovie        = "Failed to delete movie"
	ErrMovieAlreadyExists = "Movie with this title already exists"
	ErrCheckMovie         = "Failed to check existing movie"
	ErrUnauthorized       = "Only admin users are authorized to perform this action"
	ErrGetMovieReport     = "Failed to get movie report"
)
