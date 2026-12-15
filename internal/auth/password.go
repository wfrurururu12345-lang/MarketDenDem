package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	memoryCost  uint32 = 32 * 1024
	timeCost    uint32 = 3
	parallelism uint8  = 1
	saltLength         = 16
	keyLength   uint32 = 32

	hashPrefix = "$argon2id$v=19$m=32768,t=3,p=1$"
)

// Хеширование пароля
func HashPassword(password string) (string, error) {
	if len(password) < 8 || len(password) > 128 {
		return "", errors.New("Пароль: 8–128 байт")
	}

	salt := make([]byte, saltLength)

	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		timeCost,
		memoryCost,
		parallelism,
		keyLength,
	)

	encoding := base64.RawStdEncoding

	return hashPrefix +
		encoding.EncodeToString(salt) + "$" +
		encoding.EncodeToString(hash), nil
}

// Проверка пароля
func VerifyPassword(password, encodedHash string) bool {
	if len(password) < 8 || len(password) > 128 {
		return false
	}

	if !strings.HasPrefix(encodedHash, hashPrefix) {
		return false
	}

	parts := strings.Split(
		strings.TrimPrefix(encodedHash, hashPrefix),
		"$",
	)

	if len(parts) != 2 {
		return false
	}

	encoding := base64.RawStdEncoding

	salt, err := encoding.DecodeString(parts[0])
	if err != nil || len(salt) != saltLength {
		return false
	}

	expectedHash, err := encoding.DecodeString(parts[1])
	if err != nil || len(expectedHash) != int(keyLength) {
		return false
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		timeCost,
		memoryCost,
		parallelism,
		keyLength,
	)

	return subtle.ConstantTimeCompare(
		actualHash,
		expectedHash,
	) == 1
}
