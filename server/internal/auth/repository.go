package auth

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rubenalves-dev/beheer/internal/db"
)

type repository struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{
		pool: pool,
		q:    db.New(pool),
	}
}

func (r *repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		// pgx returns different errors than database/sql
		return nil, err
	}

	return &User{
		ID:             row.ID,
		Email:          row.Email,
		PasswordHash:   row.PasswordHash,
		FullName:       row.FullName,
		OrganizationID: row.OrganizationID,
		Role:           row.UserRole,
	}, nil
}

func (r *repository) CreateUserWithOrganization(ctx context.Context, userParams db.CreateUserParams, orgParams db.CreateOrganizationParams) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	qtx := r.q.WithTx(tx)

	// 1. Create Organization
	org, err := qtx.CreateOrganization(ctx, orgParams)
	if err != nil {
		return err
	}

	// 2. Create User
	user, err := qtx.CreateUser(ctx, userParams)
	if err != nil {
		return err
	}

	// 3. Link User to Organization as ADMIN
	err = qtx.LinkUserToOrganization(ctx, db.LinkUserToOrganizationParams{
		OrganizationID: org.ID,
		UserID:         user.ID,
		Role:           db.UserRoleADMIN,
	})
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
