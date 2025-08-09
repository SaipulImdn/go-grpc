package usecase

import (
	"context"
	"testing"

	"github.com/saipulimdn/go-grpc/internal/domain"
	"github.com/saipulimdn/go-grpc/internal/repository"
)

func TestUserUsecaseCreateUser(t *testing.T) {
	repo := repository.NewMemoryUserRepository()
	uc := NewUserUsecase(repo)

	req := domain.CreateUserRequest{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	user, err := uc.CreateUser(context.Background(), req)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	if user.Name != req.Name {
		t.Errorf("Expected name %s, got %s", req.Name, user.Name)
	}

	if user.Email != req.Email {
		t.Errorf("Expected email %s, got %s", req.Email, user.Email)
	}

	if user.ID == "" {
		t.Error("Expected non-empty user ID")
	}
}

func TestUserUsecaseGetUser(t *testing.T) {
	repo := repository.NewMemoryUserRepository()
	uc := NewUserUsecase(repo)

	createReq := domain.CreateUserRequest{
		Name:  "Jane Doe",
		Email: "jane@example.com",
	}

	createdUser, err := uc.CreateUser(context.Background(), createReq)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	retrievedUser, err := uc.GetUser(context.Background(), createdUser.ID)
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}

	if retrievedUser.ID != createdUser.ID {
		t.Errorf("Expected ID %s, got %s", createdUser.ID, retrievedUser.ID)
	}
}
