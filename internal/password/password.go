package password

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

type HashPasswordArgon struct {
	Time       uint32
	Memory     uint32
	Threads    uint8
	KeyLength  uint32
	SaltLength uint32
}

var ErrInvalidHash = errors.New("invalid password hash")

func NewHashPasswordArgon(time, memory uint32, threads uint8, keyLength, saltLength uint32) *HashPasswordArgon {
	return &HashPasswordArgon{
		Time:       time,
		Memory:     memory * 1024,
		Threads:    threads,
		KeyLength:  keyLength,
		SaltLength: saltLength,
	}
}

func (h *HashPasswordArgon) Hash(password string) (string, error) {
	salt := make([]byte, h.SaltLength)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("password.go/Hash, generate salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		h.Time,
		h.Memory,
		h.Threads,
		h.KeyLength,
	)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf(
		"argon2id$%d$%d$%d$%s$%s",
		h.Time,
		h.Memory,
		h.Threads,
		encodedSalt,
		encodedHash,
	), nil
}

func (h *HashPasswordArgon) Verify(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")

	if len(parts) != 6 || parts[0] != "argon2id" {
		return false, ErrInvalidHash
	}

	time, err := strconv.ParseUint(parts[1], 10, 32)
	if err != nil || time == 0 || time > 10 {
		return false, ErrInvalidHash
	}

	memory, err := strconv.ParseUint(parts[2], 10, 32)
	if err != nil || memory < 8*1024 || memory > 256*1024 {
		return false, ErrInvalidHash
	}

	threads, err := strconv.ParseUint(parts[3], 10, 8)
	if err != nil || threads == 0 || threads > 16 {
		return false, ErrInvalidHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 16 || len(salt) > 64 {
		return false, ErrInvalidHash
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expectedHash) != 32 {
		return false, ErrInvalidHash
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		uint32(time),
		uint32(memory),
		uint8(threads),
		uint32(len(expectedHash)),
	)

	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
