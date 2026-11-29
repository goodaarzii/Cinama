package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argon2Iterations  uint32 = 2
	argon2Memory      uint32 = 19 * 1024
	argon2Parallelism uint8  = 1
	argon2SaltLength         = 16
	argon2KeyLength   uint32 = 32
)

var (
	ErrPasswordMismatch = errors.New("password mismatch")
	ErrInvalidHash      = errors.New("invalid password hash")
)

type Argon2idHasher struct{}

func NewArgon2idHasher() *Argon2idHasher {
	return &Argon2idHasher{}
}

func (h *Argon2idHasher) Hash(password string) (string, error) {
	salt := make([]byte, argon2SaltLength)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		argon2Iterations,
		argon2Memory,
		argon2Parallelism,
		argon2KeyLength,
	)

	encoded := fmt.Sprintf(
		"$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argon2Memory,
		argon2Iterations,
		argon2Parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)

	return encoded, nil
}

func (h *Argon2idHasher) Verify(
	password string,
	encodedHash string,
) error {

	parts := strings.Split(encodedHash, "$")

	if len(parts) != 6 ||
		parts[1] != "argon2id" ||
		parts[2] != "v=19" {
		return ErrInvalidHash
	}

	memory, iterations, parallelism, err := parseParameters(parts[3])
	if err != nil {
		return ErrInvalidHash
	}

	// Bound stored parameters to avoid excessive resource usage.
	if memory < 8*1024 ||
		memory > 256*1024 ||
		iterations == 0 ||
		iterations > 10 ||
		parallelism == 0 ||
		parallelism > 8 {
		return ErrInvalidHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 16 || len(salt) > 64 {
		return ErrInvalidHash
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expectedHash) != int(argon2KeyLength) {
		return ErrInvalidHash
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		parallelism,
		uint32(len(expectedHash)),
	)

	if subtle.ConstantTimeCompare(actualHash, expectedHash) != 1 {
		return ErrPasswordMismatch
	}

	return nil
}

func parseParameters(value string) (
	memory uint32,
	iterations uint32,
	parallelism uint8,
	err error,
) {
	params := strings.Split(value, ",")

	if len(params) != 3 {
		return 0, 0, 0, ErrInvalidHash
	}

	values := make(map[string]string, 3)

	for _, param := range params {
		key, value, found := strings.Cut(param, "=")
		if !found {
			return 0, 0, 0, ErrInvalidHash
		}

		values[key] = value
	}

	memoryValue, err := strconv.ParseUint(values["m"], 10, 32)
	if err != nil {
		return 0, 0, 0, ErrInvalidHash
	}

	iterationsValue, err := strconv.ParseUint(values["t"], 10, 32)
	if err != nil {
		return 0, 0, 0, ErrInvalidHash
	}

	parallelismValue, err := strconv.ParseUint(values["p"], 10, 8)
	if err != nil {
		return 0, 0, 0, ErrInvalidHash
	}

	return uint32(memoryValue),
		uint32(iterationsValue),
		uint8(parallelismValue),
		nil
}
