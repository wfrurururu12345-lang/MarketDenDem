package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestMarketDenDemToken(t *testing.T) {
	manager := NewTokenManager(
		"test-secret-for-marketdendem-123456789",
	)

	userID := "a19e79c2-70de-4e8e-a83f-3e09a610721d"

	token, err := manager.Issue(userID)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("valid_token", func(t *testing.T) {
		got, err := manager.Validate(token)

		if err != nil || got != userID {
			t.Fatal("valid token was rejected")
		}
	})

	t.Run("damaged_token", func(t *testing.T) {
		if _, err := manager.Validate(token + "broken"); err == nil {
			t.Fatal("damaged token was accepted")
		}
	})

	t.Run("wrong_secret", func(t *testing.T) {
		other := NewTokenManager(
			"another-test-secret-123456789012345",
		)

		if _, err := other.Validate(token); err == nil {
			t.Fatal("incorrect signature was accepted")
		}
	})

	t.Run("expired_token", func(t *testing.T) {
		claims := jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Subject:   userID,
			Audience:  jwt.ClaimStrings{tokenAudience},
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		}

		expired := jwt.NewWithClaims(
			jwt.SigningMethodHS256,
			claims,
		)

		raw, err := expired.SignedString(manager.secret)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := manager.Validate(raw); err == nil {
			t.Fatal("expired token was accepted")
		}
	})
}
