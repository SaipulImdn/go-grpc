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
	users map[string]*domain.User
	mutex sync.RWMutex
}

func NewMemoryUserRepository() domain.UserRepository {
	return &memoryUserRepository{
		users: make(map[string]*domain.User),
	}
}

func (r *memoryUserRepository) Create(ctx context.Context, user *domain.User) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	r.users[user.ID] = user
	return nil
}

func (r *memoryUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (r *memoryUserRepository) Update(ctx context.Context, user *domain.User) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	existingUser, exists := r.users[user.ID]
	if !exists {
		return ErrUserNotFound
	}

	existingUser.Name = user.Name
	existingUser.Email = user.Email
	existingUser.UpdatedAt = time.Now()
	return nil
}

func (r *memoryUserRepository) Delete(ctx context.Context, id string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.users[id]; !exists {
		return ErrUserNotFound
	}

	delete(r.users, id)
	return nil
}

func (r *memoryUserRepository) List(ctx context.Context, page, limit int32) ([]domain.User, int32, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var users []domain.User
	total := int32(len(r.users))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	start := (page - 1) * limit
	end := start + limit

	i := int32(0)
	for _, user := range r.users {
		if i >= start && i < end {
			users = append(users, *user)
		}
		i++
		if i >= end {
			break
		}
	}

	return users, total, nil
}
