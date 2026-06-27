package jwtutil

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

const LocalDevSecret = "local-dev-secret"

type Claims struct {
	UserID        string `json:"user_id"`
	AccountNumber string `json:"account_number"`
	Exp           int64  `json:"exp"`
}

func SecretFromEnv() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return LocalDevSecret
	}
	return secret
}

func GenerateToken(secret, userID, accountNumber string, expiresAt time.Time) (string, error) {
	header := map[string]string{"alg": "HS256", "typ": "JWT"}
	claims := Claims{UserID: userID, AccountNumber: accountNumber, Exp: expiresAt.Unix()}

	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	encodedHeader := base64.RawURLEncoding.EncodeToString(headerJSON)
	encodedClaims := base64.RawURLEncoding.EncodeToString(claimsJSON)
	signingInput := encodedHeader + "." + encodedClaims
	signature := sign(secret, signingInput)
	return signingInput + "." + signature, nil
}

func ParseToken(secret, token string, now time.Time) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid token")
	}

	signingInput := parts[0] + "." + parts[1]
	expectedSignature := sign(secret, signingInput)
	if !hmac.Equal([]byte(expectedSignature), []byte(parts[2])) {
		return nil, errors.New("invalid token")
	}

	claimsJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("invalid token")
	}

	var claims Claims
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		return nil, errors.New("invalid token")
	}

	if claims.UserID == "" || claims.AccountNumber == "" || claims.Exp == 0 {
		return nil, errors.New("invalid token")
	}
	if now.Unix() >= claims.Exp {
		return nil, errors.New("token expired")
	}

	return &claims, nil
}

func sign(secret, signingInput string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
