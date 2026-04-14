package user

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ustithegod/event-booker/internal/domain"
	userrepo "github.com/ustithegod/event-booker/internal/repository/user"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrInvalidEmail = errors.New("invalid email")
var ErrPasswordTooShort = errors.New("password must be at least 8 characters")
var ErrInvalidName = errors.New("name is required")

// Service provides business logic for users.
type Service struct {
	repo *userrepo.Repository
}

// NewService creates a new Service.
func NewService(repo *userrepo.Repository) *Service {
	return &Service{repo: repo}
}

// CreateUser creates a new user with generated ID and timestamp.
func (s *Service) CreateUser(ctx context.Context, email, password, name string) (domain.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	name = strings.TrimSpace(name)

	if !isValidEmail(email) {
		return domain.User{}, ErrInvalidEmail
	}
	if len(password) < 8 {
		return domain.User{}, ErrPasswordTooShort
	}
	if name == "" {
		return domain.User{}, ErrInvalidName
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, err
	}

	user := domain.User{
		ID:        uuid.New(),
		Email:     email,
		Password:  string(passwordHash),
		Name:      name,
		CreatedAt: time.Now().UTC(),
	}

	return s.repo.CreateUser(ctx, &user)
}

// GetUserByID returns a user by ID.
func (s *Service) GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return s.repo.GetUserByID(ctx, id)
}

// GetUserByEmail returns a user by email.
func (s *Service) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	return s.repo.GetUserByEmail(ctx, email)
}

// AuthenticateUser verifies email and password.
func (s *Service) AuthenticateUser(ctx context.Context, email, password string) (domain.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return domain.User{}, ErrInvalidCredentials
	}

	return user, nil
}

func isValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}

	parts := strings.Split(addr.Address, "@")
	if len(parts) != 2 {
		return false
	}

	domain := parts[1]
	return strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}
