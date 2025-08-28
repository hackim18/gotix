package constants

const (
	UserRegistered     = "user registered successfully"
	UserLoggedIn       = "user logged in successfully"
	TokenRefreshed     = "token refreshed successfully"
	UserProfileFetched = "user profile fetched successfully"
)

const (
	ErrUserAlreadyExists      = "user with this email already exists"
	ErrCheckUser              = "failed to check user"
	ErrInvalidEmailOrPassword = "invalid email or password"
	ErrProcessPassword        = "failed to process password"
	ErrGenerateAccessToken    = "failed to generate access token"
	ErrGenerateRefreshToken   = "failed to generate refresh token"
	ErrRefreshToken           = "failed to refresh token"
	ErrCreateUser             = "failed to create user"
	ErrCommitTransaction      = "failed to commit transaction"
	ErrUserNotFound           = "user not found"
)
