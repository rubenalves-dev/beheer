package auth

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rubenalves-dev/beheer/internal/db"
)

type User struct {
	ID             uuid.UUID
	Email          string
	PasswordHash   string
	FullName       string
	OrganizationID pgtype.UUID
	Role           db.NullUserRole
}

type Service interface {
	Login(ctx context.Context, email, password string) (string, error)
	Register(ctx context.Context, params RegisterParams) error
}

type RegisterParams struct {
	Email            string
	Password         string
	FullName         string
	OrganizationName string
}

type Repository interface {
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	CreateUserWithOrganization(ctx context.Context, user db.CreateUserParams, org db.CreateOrganizationParams) error
}