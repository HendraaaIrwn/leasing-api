package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hendra/honda-api-v1/internal/account/domain"
	"github.com/hendra/honda-api-v1/internal/account/infrastructure/memory"
	"github.com/hendra/honda-api-v1/internal/platform/auth"
	"github.com/hendra/honda-api-v1/internal/platform/clock"
)

func newTestService() *Service {
	repo := memory.NewStore()
	return NewService(repo, repo, auth.NewService("secret"), clock.SystemClock{}, 15*time.Minute, 24*time.Hour)
}

func TestService_LoginPINSuccess(t *testing.T) {
	svc := newTestService()
	pin := "123456"
	result, err := svc.Login(context.Background(), LoginInput{
		Identifier:  "+6281212345678",
		PIN:         &pin,
		LoginMethod: "pin",
	})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if result.AccessToken == "" || result.RefreshToken == "" {
		t.Fatalf("token not generated")
	}
	if result.User.UserID == 0 {
		t.Fatalf("missing user")
	}
}

func TestService_LoginInvalidPIN(t *testing.T) {
	svc := newTestService()
	pin := "000000"
	_, err := svc.Login(context.Background(), LoginInput{
		Identifier:  "+6281212345678",
		PIN:         &pin,
		LoginMethod: "pin",
	})
	if err == nil {
		t.Fatalf("expected login error")
	}
}

func TestService_RefreshSuccess(t *testing.T) {
	svc := newTestService()
	pin := "123456"
	login, err := svc.Login(context.Background(), LoginInput{
		Identifier:  "+6281212345678",
		PIN:         &pin,
		LoginMethod: "pin",
	})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}

	refresh, err := svc.Refresh(context.Background(), RefreshInput{RefreshToken: login.RefreshToken})
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if refresh.AccessToken == "" || refresh.RefreshToken == "" {
		t.Fatalf("refresh token result missing")
	}
}

func TestService_LoginLockedAfterFiveInvalidAttempts(t *testing.T) {
	svc := newTestService()
	wrong := "000000"
	for i := 0; i < 5; i++ {
		_, err := svc.Login(context.Background(), LoginInput{
			Identifier:  "+6281212345678",
			PIN:         &wrong,
			LoginMethod: "pin",
		})
		if err == nil {
			t.Fatalf("expected invalid credential on attempt %d", i+1)
		}
	}

	correct := "123456"
	_, err := svc.Login(context.Background(), LoginInput{
		Identifier:  "+6281212345678",
		PIN:         &correct,
		LoginMethod: "pin",
	})
	if err == nil || !errors.Is(err, domain.ErrUserLocked) {
		t.Fatalf("expected user locked, got %v", err)
	}
}
