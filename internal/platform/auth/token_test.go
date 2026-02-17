package auth

import (
	"testing"
	"time"
)

func TestService_GenerateParse(t *testing.T) {
	svc := NewService("secret")
	tok, err := svc.Generate(Claims{Sub: 10, Typ: "access", Roles: []string{"SUPER_ADMIN"}}, time.Minute)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	claims, err := svc.Parse(tok)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	if claims.Sub != 10 {
		t.Fatalf("unexpected sub: %d", claims.Sub)
	}
	if claims.Typ != "access" {
		t.Fatalf("unexpected type: %s", claims.Typ)
	}
}

func TestService_ParseExpired(t *testing.T) {
	svc := NewService("secret")
	tok, err := svc.Generate(Claims{Sub: 1, Typ: "access"}, -time.Second)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	_, err = svc.Parse(tok)
	if err == nil {
		t.Fatalf("expected expired token error")
	}
}
