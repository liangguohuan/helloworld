package biz

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"helloworld/internal/conf"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID              int64
	Name            string
	Email           string
	EmailVerifiedAt *time.Time
	Password        string
	RememberToken   *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Phone           *string
}

// ListUserParams defines parameters for listing users.
type ListUserParams struct {
	ListParams
	Name string
}

type UserRepo interface {
	CreateUser(context.Context, *User) (*User, error)
	UpdateUser(context.Context, *User) (*User, error)
	DeleteUser(context.Context, int64) error
	GetUser(context.Context, int64) (*User, error)
	ListUser(ctx context.Context, params *ListUserParams) ([]*User, int64, error)
	FindByEmail(context.Context, string) (*User, error)
}

type UserUsecase struct {
	repo UserRepo
	auth *conf.Auth
	log  *log.Helper
}

func NewUserUsecase(repo UserRepo, auth *conf.Auth, logger log.Logger) *UserUsecase {
	return &UserUsecase{repo: repo, auth: auth, log: log.NewHelper(logger)}
}

func (uc *UserUsecase) Login(ctx context.Context, email, password string) (string, error) {
	u, err := uc.repo.FindByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return "", errors.Unauthorized("AUTHENTICATION_FAILED", "invalid email or password")
	}
	return uc.generateToken(u.ID)
}

func (uc *UserUsecase) generateToken(userID int64) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id": fmt.Sprintf("%d", userID),      // Convert to string for consistent parsing
		"jti":     generateJTI(),                  // JWT ID for potential revocation
		"iat":     now.Unix(),                     // issued at
		"exp":     now.Add(time.Hour * 24).Unix(), // expires in 24 hours
		"iss":     "helloworld",                   // issuer
		"aud":     "api",                          // audience
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(uc.auth.Key))
}

// generateJTI generates a unique JWT ID for potential token revocation
func generateJTI() string {
	return fmt.Sprintf("jti_%d_%d", time.Now().UnixNano(), rand.Int63())
}

func (uc *UserUsecase) Create(ctx context.Context, u *User) (*User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u.Password = string(hashedPassword)
	return uc.repo.CreateUser(ctx, u)
}

func (uc *UserUsecase) Update(ctx context.Context, u *User) (*User, error) {
	return uc.repo.UpdateUser(ctx, u)
}

func (uc *UserUsecase) Delete(ctx context.Context, id int64) error {
	return uc.repo.DeleteUser(ctx, id)
}

func (uc *UserUsecase) Get(ctx context.Context, id int64) (*User, error) {
	return uc.repo.GetUser(ctx, id)
}

func (uc *UserUsecase) List(ctx context.Context, params *ListUserParams) ([]*User, int64, error) {
	return uc.repo.ListUser(ctx, params)
}
