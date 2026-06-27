package jwtutil

import (
	"testing"
	"time"
)

func TestGenerateAndParseToken(t *testing.T) {
	now := time.Unix(1000, 0)
	token, err := GenerateToken("secret", "U1", "URN1001", now.Add(time.Hour))
	if err != nil {
		t.Fatalf("GenerateToken error: %v", err)
	}

	claims, err := ParseToken("secret", token, now)
	if err != nil {
		t.Fatalf("ParseToken error: %v", err)
	}
	if claims.UserID != "U1" || claims.AccountNumber != "URN1001" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestParseTokenRejectsExpiredToken(t *testing.T) {
	now := time.Unix(1000, 0)
	token, err := GenerateToken("secret", "U1", "URN1001", now.Add(-time.Minute))
	if err != nil {
		t.Fatalf("GenerateToken error: %v", err)
	}

	if _, err := ParseToken("secret", token, now); err == nil {
		t.Fatal("expected expired token error")
	}
}

func TestParseTokenRejectsInvalidSignature(t *testing.T) {
	now := time.Unix(1000, 0)
	token, err := GenerateToken("secret", "U1", "URN1001", now.Add(time.Hour))
	if err != nil {
		t.Fatalf("GenerateToken error: %v", err)
	}

	if _, err := ParseToken("other-secret", token, now); err == nil {
		t.Fatal("expected invalid token error")
	}
}
