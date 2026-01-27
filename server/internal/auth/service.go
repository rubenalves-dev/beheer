package auth

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rubenalves-dev/beheer/internal/db"
	"github.com/rubenalves-dev/beheer/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type service struct {
	repo      Repository
	jwtSecret string
}

func NewService(repo Repository, jwtSecret string) Service {
	return &service{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (s *service) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return "", err
	}

	if user == nil {
		return "", domain.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", domain.ErrUnauthorized
	}

	// Generate JWT
	claims := &domain.UserClaims{
		UserID: user.ID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	if user.OrganizationID.Valid {
		id := uuid.UUID(user.OrganizationID.Bytes)
		claims.OrganizationID = id.String()
	}
	if user.Role.Valid {
		claims.Role = string(user.Role.UserRole)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (s *service) Register(ctx context.Context, params RegisterParams) error {
	// 1. Hash Password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(params.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// 2. Generate Slug
	// Simple slug generation: lowercase and replace spaces with hyphens
	slug := domain.GenerateSlug(params.OrganizationName)

	// 3. Create User and Organization
	err = s.repo.CreateUserWithOrganization(ctx, db.CreateUserParams{
		Email:        params.Email,
		PasswordHash: string(hashedPassword),
		FullName:     params.FullName,
	}, db.CreateOrganizationParams{
		Name: params.OrganizationName,
		Slug: slug,
	})

	if err != nil {
		return err
	}

	return nil
}