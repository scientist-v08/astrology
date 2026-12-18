package token

import (
	"log"
	"os"
	"time"

	"github.com/aead/chacha20poly1305"
	"github.com/o1egl/paseto"
)

var (
	pasetoV2     *paseto.V2
	symmetricKey []byte
)

// Init initializes the PASETO engine using SYMMETRIC_KEY from the environment
func Init() {
	key := os.Getenv("SYMMETRIC_KEY")
	if len(key) != chacha20poly1305.KeySize {
		log.Fatalf("invalid key size: must be exactly %d characters", chacha20poly1305.KeySize)
	}

	pasetoV2 = paseto.NewV2()
	symmetricKey = []byte(key)
}

// CreateToken creates a new token for a specific username and duration
func CreateToken(username string, duration time.Duration, tokenType TokenType) (string, *Payload, error) {
	payload, err := NewPayload(username, duration, tokenType)
	if err != nil {
		return "", payload, err
	}

	token, err := pasetoV2.Encrypt(symmetricKey, payload, nil)
	return token, payload, err
}

// VerifyToken checks if the token is valid or not
func VerifyToken(token string, tokenType TokenType) (*Payload, error) {
	payload := &Payload{}

	err := pasetoV2.Decrypt(token, symmetricKey, payload, nil)
	if err != nil {
		return nil, ErrInvalidToken
	}

	err = Valid(tokenType, payload)
	if err != nil {
		return nil, err
	}

	return payload, nil
}
