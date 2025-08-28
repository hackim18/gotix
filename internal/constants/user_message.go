package constants

const (
	UserRegistered     = "User registered successfully"
	UserLoggedIn       = "User logged in successfully"
	TokenRefreshed     = "Token refreshed successfully"
	UserProfileFetched = "User profile fetched successfully"
)

const (
	ErrUserAlreadyExists      = "User with this email already exists"
	ErrCheckUser              = "Failed to check user"
	ErrInvalidEmailOrPassword = "Invalid email or password"
	ErrProcessPassword        = "Failed to process password"
	ErrGenerateAccessToken    = "Failed to generate access token"
	ErrGenerateRefreshToken   = "Failed to generate refresh token"
	ErrRefreshToken           = "Failed to refresh token"
	ErrCreateUser             = "Failed to create user"
	ErrCommitTransaction      = "Failed to commit transaction"
	ErrUserNotFound           = "User not found"
)
