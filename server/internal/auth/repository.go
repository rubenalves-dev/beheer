package auth

import (
	"context"
	"database/sql"
	"errors"

	"github.com/rubenalves-dev/beheer/internal/db"
)

type repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) Repository {
	return &repository{q: q}
}

func (r *repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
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
