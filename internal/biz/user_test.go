package biz

import (
	"context"
	"testing"

	"helloworld/internal/conf"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"golang.org/x/crypto/bcrypt"
)

func TestUserUsecase_Login_Success(t *testing.T) {
	// Setup
	repo := NewFakeUserRepo()
	authConfig := &conf.Auth{
		Key: "test-secret-key",
	}
	logger := log.NewStdLogger(nil)
	uc := NewUserUsecase(repo, authConfig, logger)

	// Create a user first
	ctx := context.Background()
	email := "test@example.com"
	password := "password123"

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	user := &User{
		Name:     "Test User",
		Email:    email,
		Password: string(hashedPassword),
	}

	_, err = repo.CreateUser(ctx, user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Execute login
	token, err := uc.Login(ctx, email, password)

	// Verify
	if err != nil {
		t.Errorf("Login failed: %v", err)
	}
	if token == "" {
		t.Error("Expected token, got empty string")
	}
}

func TestUserUsecase_Login_UserNotFound(t *testing.T) {
	// Setup
	repo := NewFakeUserRepo()
	authConfig := &conf.Auth{
		Key: "test-secret-key",
	}
	logger := log.NewStdLogger(nil)
	uc := NewUserUsecase(repo, authConfig, logger)

	// Test data
	ctx := context.Background()
	email := "nonexistent@example.com"
	password := "password123"

	// Execute
	token, err := uc.Login(ctx, email, password)

	// Verify
	if err == nil {
		t.Error("Expected error for non-existent user")
	}
	if !errors.IsNotFound(err) {
		t.Errorf("Expected NotFound error, got: %v", err)
	}
	if token != "" {
		t.Error("Expected empty token for failed login")
	}
}

func TestUserUsecase_Login_WrongPassword(t *testing.T) {
	// Setup
	repo := NewFakeUserRepo()
	authConfig := &conf.Auth{
		Key: "test-secret-key",
	}
	logger := log.NewStdLogger(nil)
	uc := NewUserUsecase(repo, authConfig, logger)

	// Create a user first
	ctx := context.Background()
	email := "test@example.com"
	correctPassword := "correctpassword"
	wrongPassword := "wrongpassword"

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(correctPassword), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	user := &User{
		Name:     "Test User",
		Email:    email,
		Password: string(hashedPassword),
	}

	_, err = repo.CreateUser(ctx, user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Execute with wrong password
	token, err := uc.Login(ctx, email, wrongPassword)

	// Verify
	if err == nil {
		t.Error("Expected error for wrong password")
	}
	if !errors.IsUnauthorized(err) {
		t.Errorf("Expected Unauthorized error, got: %v", err)
	}
	if token != "" {
		t.Error("Expected empty token for failed login")
	}
}

func TestUserUsecase_CreateUser_Success(t *testing.T) {
	// Setup
	repo := NewFakeUserRepo()
	authConfig := &conf.Auth{
		Key: "test-secret-key",
	}
	logger := log.NewStdLogger(nil)
	uc := NewUserUsecase(repo, authConfig, logger)

	// Test data
	ctx := context.Background()
	originalPassword := "password123"
	user := &User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: originalPassword,
	}

	// Execute
	result, err := uc.Create(ctx, user)

	// Verify
	if err != nil {
		t.Fatalf("Create user failed: %v", err)
	}
	if result == nil {
		t.Fatal("Expected user, got nil")
	}
	if result.ID == 0 {
		t.Error("Expected non-zero ID")
	}
	if result.Name != user.Name {
		t.Errorf("Expected name %s, got %s", user.Name, result.Name)
	}
	if result.Email != user.Email {
		t.Errorf("Expected email %s, got %s", user.Email, result.Email)
	}

	// Debug output
	t.Logf("Original password: %s", originalPassword)
	t.Logf("Result password: %s", result.Password)
	t.Logf("User password (mutated): %s", user.Password)

	// Password should be hashed (not equal to original plain text)
	if result.Password == originalPassword {
		t.Error("Password should be hashed")
	}
	// Verify password can be verified with original password
	err = bcrypt.CompareHashAndPassword([]byte(result.Password), []byte(originalPassword))
	if err != nil {
		t.Errorf("Password verification failed: %v", err)
	}
}

func TestUserUsecase_GetUser_Success(t *testing.T) {
	// Setup
	repo := NewFakeUserRepo()
	authConfig := &conf.Auth{
		Key: "test-secret-key",
	}
	logger := log.NewStdLogger(nil)
	uc := NewUserUsecase(repo, authConfig, logger)

	// Create a user first
	ctx := context.Background()
	user := &User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}

	createdUser, err := repo.CreateUser(ctx, user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Execute get
	result, err := uc.Get(ctx, createdUser.ID)

	// Verify
	if err != nil {
		t.Errorf("Get user failed: %v", err)
	}
	if result == nil {
		t.Fatal("Expected user, got nil")
	}
	if result.ID != createdUser.ID {
		t.Errorf("Expected ID %d, got %d", createdUser.ID, result.ID)
	}
	if result.Name != user.Name {
		t.Errorf("Expected name %s, got %s", user.Name, result.Name)
	}
	if result.Email != user.Email {
		t.Errorf("Expected email %s, got %s", user.Email, result.Email)
	}
}

func TestUserUsecase_ListUsers_Success(t *testing.T) {
	// Setup
	repo := NewFakeUserRepo()
	authConfig := &conf.Auth{
		Key: "test-secret-key",
	}
	logger := log.NewStdLogger(nil)
	uc := NewUserUsecase(repo, authConfig, logger)

	// Create users first
	ctx := context.Background()
	users := []*User{
		{
			Name:     "Test User 1",
			Email:    "test1@example.com",
			Password: "password123",
		},
		{
			Name:     "Test User 2",
			Email:    "test2@example.com",
			Password: "password456",
		},
		{
			Name:     "Another User",
			Email:    "another@example.com",
			Password: "password789",
		},
	}

	for _, user := range users {
		_, err := repo.CreateUser(ctx, user)
		if err != nil {
			t.Fatalf("Failed to create user: %v", err)
		}
	}

	// Test listing with search
	params := &ListUserParams{
		ListParams: ListParams{
			Page:     1,
			PageSize: 10,
		},
		Name: "Test", // Should match first two users
	}

	// Execute
	result, total, err := uc.List(ctx, params)

	// Verify
	if err != nil {
		t.Errorf("List users failed: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("Expected 2 users, got %d", len(result))
	}
	if total != 2 {
		t.Errorf("Expected total 2, got %d", total)
	}

	// Verify users match search
	for _, user := range result {
		if user.Name != "Test User 1" && user.Name != "Test User 2" {
			t.Errorf("Unexpected user name: %s", user.Name)
		}
	}
}

func TestUserUsecase_DeleteUser_Success(t *testing.T) {
	// Setup
	repo := NewFakeUserRepo()
	authConfig := &conf.Auth{
		Key: "test-secret-key",
	}
	logger := log.NewStdLogger(nil)
	uc := NewUserUsecase(repo, authConfig, logger)

	// Create a user first
	ctx := context.Background()
	user := &User{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}

	createdUser, err := repo.CreateUser(ctx, user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Execute delete
	err = uc.Delete(ctx, createdUser.ID)

	// Verify
	if err != nil {
		t.Errorf("Delete user failed: %v", err)
	}

	// Verify user is deleted
	_, err = uc.Get(ctx, createdUser.ID)
	if err == nil {
		t.Error("Expected error when getting deleted user")
	}
	if !errors.IsNotFound(err) {
		t.Errorf("Expected NotFound error, got: %v", err)
	}
}
