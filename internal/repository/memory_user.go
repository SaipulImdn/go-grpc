package repository

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/saipulimdn/go-grpc/internal/domain"
)

var ErrUserNotFound = errors.New("user not found")

type memoryUserRepository struct {
    users sync.Map
}

func NewMemoryUserRepository() domain.UserRepository {
    return &memoryUserRepository{}
}

func (r *memoryUserRepository) Create(ctx context.Context, user *domain.User) error {
    now := time.Now()
    user.CreatedAt = now
    user.UpdatedAt = now   
    r.users.Store(user.ID, user)
    return nil
}

func (r *memoryUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
    val, ok := r.users.Load(id)
    if !ok {
        return nil, ErrUserNotFound
    }
    user, _ := val.(*domain.User)
    return user, nil
}

func (r *memoryUserRepository) Update(ctx context.Context, user *domain.User) error {
    val, ok := r.users.Load(user.ID)
    if !ok {
        return ErrUserNotFound
    }
    existingUser, _ := val.(*domain.User)
    existingUser.Name = user.Name
    existingUser.Email = user.Email
    existingUser.UpdatedAt = time.Now()
    r.users.Store(user.ID, existingUser)
    return nil
}

func (r *memoryUserRepository) Delete(ctx context.Context, id string) error {
    _, ok := r.users.Load(id)
    if !ok {
        return ErrUserNotFound
    }
    r.users.Delete(id)
    return nil
}

func (r *memoryUserRepository) List(ctx context.Context, page, limit int32) ([]domain.User, int32, error) {
    var users []domain.User
    var total int32

    r.users.Range(func(_, value any) bool {
        user, _ := value.(*domain.User)
        users = append(users, *user)
        total++
        return true
    })

    if page < 1 {
        page = 1
    }
    if limit < 1 {
        limit = 10
    }

    start := (page - 1) * limit
    end := start + limit
    if start > total {
        return []domain.User{}, total, nil
    }
    if end > total {
        end = total
    }

    return users[start:end], total, nil
}