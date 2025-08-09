package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/saipulimdn/go-grpc/internal/domain"
)

type userUsecase struct {
	userRepo domain.UserRepository
}

func NewUserUsecase(userRepo domain.UserRepository) domain.UserUsecase {
	return &userUsecase{
		userRepo: userRepo,
	}
}

func (u *userUsecase) CreateUser(ctx context.Context, req domain.CreateUserRequest) (*domain.User, error) {
	user := &domain.User{
		ID:    uuid.New().String(),
		Name:  req.Name,
		Email: req.Email,
	}

	err := u.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *userUsecase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return u.userRepo.GetByID(ctx, id)
}

func (u *userUsecase) UpdateUser(ctx context.Context, req domain.UpdateUserRequest) (*domain.User, error) {
	user := &domain.User{
		ID:    req.ID,
		Name:  req.Name,
		Email: req.Email,
	}

	err := u.userRepo.Update(ctx, user)
	if err != nil {
		return nil, err
	}

	return u.userRepo.GetByID(ctx, req.ID)
}

func (u *userUsecase) DeleteUser(ctx context.Context, id string) error {
	return u.userRepo.Delete(ctx, id)
}

func (u *userUsecase) ListUsers(ctx context.Context, req domain.ListUsersRequest) (*domain.ListUsersResponse, error) {
	users, total, err := u.userRepo.List(ctx, req.Page, req.Limit)
	if err != nil {
		return nil, err
	}

	return &domain.ListUsersResponse{
		Users: users,
		Total: total,
	}, nil
}
