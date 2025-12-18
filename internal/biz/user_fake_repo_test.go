package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
)

// FakeUserRepo is a fake implementation of UserRepo for testing
type FakeUserRepo struct {
	users      map[int64]*User
	emailIndex map[string]*User
	nextID     int64
}

func NewFakeUserRepo() *FakeUserRepo {
	return &FakeUserRepo{
		users:      make(map[int64]*User),
		emailIndex: make(map[string]*User),
		nextID:     1,
	}
}

func (f *FakeUserRepo) CreateUser(ctx context.Context, user *User) (*User, error) {
	// Create a copy to avoid mutation issues
	userCopy := *user
	userCopy.ID = f.nextID
	f.nextID++
	userCopy.CreatedAt = time.Now()
	userCopy.UpdatedAt = userCopy.CreatedAt

	f.users[userCopy.ID] = &userCopy
	f.emailIndex[userCopy.Email] = &userCopy

	// Return the copy
	return &userCopy, nil
}

func (f *FakeUserRepo) UpdateUser(ctx context.Context, user *User) (*User, error) {
	existing, ok := f.users[user.ID]
	if !ok {
		return nil, errors.NotFound("USER_NOT_FOUND", "user not found")
	}

	// Update fields
	existing.Name = user.Name
	existing.Email = user.Email
	if user.Password != "" {
		existing.Password = user.Password
	}
	existing.UpdatedAt = time.Now()

	// Update email index if email changed
	if existing.Email != user.Email {
		delete(f.emailIndex, existing.Email)
		f.emailIndex[user.Email] = existing
	}

	// Return a copy
	result := *existing
	return &result, nil
}

func (f *FakeUserRepo) DeleteUser(ctx context.Context, id int64) error {
	user, ok := f.users[id]
	if !ok {
		return errors.NotFound("USER_NOT_FOUND", "user not found")
	}

	delete(f.users, id)
	delete(f.emailIndex, user.Email)
	return nil
}

func (f *FakeUserRepo) GetUser(ctx context.Context, id int64) (*User, error) {
	user, ok := f.users[id]
	if !ok {
		return nil, errors.NotFound("USER_NOT_FOUND", "user not found")
	}

	// Return a copy
	result := *user
	return &result, nil
}

func (f *FakeUserRepo) ListUser(ctx context.Context, params *ListUserParams) ([]*User, int64, error) {
	var results []*User
	for _, user := range f.users {
		if params.Name == "" || containsName(user.Name, params.Name) {
			// Return a copy
			userCopy := *user
			results = append(results, &userCopy)
		}
	}

	// Simple pagination
	start := int((params.Page - 1) * params.PageSize)
	if start < 0 {
		start = 0
	}
	end := start + int(params.PageSize)
	if end > len(results) {
		end = len(results)
	}

	if start >= len(results) {
		return []*User{}, int64(len(results)), nil
	}

	return results[start:end], int64(len(results)), nil
}

// containsName checks if string a contains string b (case-sensitive)
func containsName(a, b string) bool {
	return len(b) == 0 || (len(a) >= len(b) && a[:len(b)] == b)
}

func (f *FakeUserRepo) FindByEmail(ctx context.Context, email string) (*User, error) {
	user, ok := f.emailIndex[email]
	if !ok {
		return nil, errors.NotFound("USER_NOT_FOUND", "user not found")
	}

	// Return a copy
	result := *user
	return &result, nil
}
