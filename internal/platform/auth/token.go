package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	// ErrInvalidToken indicates token format/signature mismatch.
	ErrInvalidToken = errors.New("invalid token")
	// ErrExpiredToken indicates exp claim already passed.
	ErrExpiredToken = errors.New("expired token")
)

// Claims defines auth claims carried by access and refresh token.
type Claims struct {
	Sub         int64    `json:"sub"`
	Exp         int64    `json:"exp"`
	Roles       []string `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	Typ         string   `json:"typ"`
}

// Service issues and validates HS256 JWT tokens.
type Service struct {
	secret []byte
}

// NewService creates token service with shared secret.
func NewService(secret string) *Service {
	return &Service{secret: []byte(secret)}
}

// Generate creates signed token string for given claims payload.
func (s *Service) Generate(claims Claims, ttl time.Duration) (string, error) {
	head := map[string]string{"alg": "HS256", "typ": "JWT"}
	headJSON, err := json.Marshal(head)
	if err != nil {
		return "", fmt.Errorf("marshal token header: %w", err)
	}

	claims.Exp = time.Now().Add(ttl).Unix()
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("marshal token claims: %w", err)
	}

	headerEnc := base64.RawURLEncoding.EncodeToString(headJSON)
	claimsEnc := base64.RawURLEncoding.EncodeToString(claimsJSON)
	unsigned := headerEnc + "." + claimsEnc
	sig := s.sign(unsigned)

	return unsigned + "." + sig, nil
}

// Parse validates signed token and returns claims.
func (s *Service) Parse(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrInvalidToken
	}
	unsigned := parts[0] + "." + parts[1]
	expected := s.sign(unsigned)
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return Claims{}, ErrInvalidToken
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}

	var claims Claims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return Claims{}, ErrInvalidToken
	}

	if claims.Exp <= time.Now().Unix() {
		return Claims{}, ErrExpiredToken
	}

	return claims, nil
}

func (s *Service) sign(unsigned string) string {
	h := hmac.New(sha256.New, s.secret)
	_, _ = h.Write([]byte(unsigned))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}
