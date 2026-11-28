package utils

import (
	"testing"
	"time"

	"github.com/hackim18/gotix/internal/entity"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/spf13/viper"
)

func newTestJWT(secret string) *JWTHelper {
	v := viper.New()
	v.Set("JWT_SECRET", secret)
	return NewJWT(v)
}

func TestJWT_AccessTokenRoundTrip(t *testing.T) {
	helper := newTestJWT("test-secret")
	id := uuid.New()

	token, exp, err := helper.GenerateAccessToken(id, "user@example.com", entity.RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}
	if exp <= time.Now().Unix() {
		t.Errorf("expiry %d is not in the future", exp)
	}

	claims, err := helper.DecodeAccessToken(token)
	if err != nil {
		t.Fatalf("DecodeAccessToken returned error: %v", err)
	}
	if claims["sub"] != id.String() || claims["email"] != "user@example.com" || claims["role"] != string(entity.RoleAdmin) {
		t.Errorf("unexpected claims: %v", claims)
	}
	if claims["aud"] != "gotix-api" || claims["iss"] != "gotix-auth" {
		t.Errorf("unexpected aud/iss: %v / %v", claims["aud"], claims["iss"])
	}
}

func TestJWT_RefreshTokenRoundTrip(t *testing.T) {
	helper := newTestJWT("test-secret")
	id := uuid.New()

	token, exp, err := helper.GenerateRefreshToken(id)
	if err != nil {
		t.Fatalf("GenerateRefreshToken returned error: %v", err)
	}
	if exp <= time.Now().Add(24*time.Hour).Unix() {
		t.Errorf("refresh token should outlive the access token, expiry %d", exp)
	}

	claims, err := helper.DecodeRefreshToken(token)
	if err != nil {
		t.Fatalf("DecodeRefreshToken returned error: %v", err)
	}
	if claims["sub"] != id.String() {
		t.Errorf("sub = %v, want %s", claims["sub"], id)
	}
}

func TestJWT_DecodeRejectsTokenSignedWithAnotherSecret(t *testing.T) {
	token, _, err := newTestJWT("secret-a").GenerateAccessToken(uuid.New(), "user@example.com", entity.RoleUser)
	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}
	if _, err := newTestJWT("secret-b").DecodeAccessToken(token); err == nil {
		t.Fatal("expected an error for a token signed with a different secret")
	}
}

func TestJWT_DecodeRejectsExpiredToken(t *testing.T) {
	secret := "test-secret"
	expired := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": uuid.New().String(),
		"exp": time.Now().Add(-time.Minute).Unix(),
	})
	token, err := expired.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("signing test token: %v", err)
	}
	if _, err := newTestJWT(secret).DecodeAccessToken(token); err == nil {
		t.Fatal("expected an error for an expired token")
	}
}

func TestJWT_DecodeRejectsNoneAlgorithm(t *testing.T) {
	unsigned := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"sub": uuid.New().String(),
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	token, err := unsigned.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("signing test token: %v", err)
	}
	if _, err := newTestJWT("test-secret").DecodeAccessToken(token); err == nil {
		t.Fatal("expected an error for a token using the none algorithm")
	}
}
