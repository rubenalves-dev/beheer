package enrollment

import (
	"context"

	"github.com/google/uuid"
	"github.com/rubenalves-dev/beheer/internal/db"
)

type repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) Repository {
	return &repository{q: q}
}

func (r *repository) CreateEnrollment(ctx context.Context, arg db.CreateEnrollmentParams) (db.Enrollment, error) {
	return r.q.CreateEnrollment(ctx, arg)
}

func (r *repository) GetEnrollmentByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Enrollment, error) {
	return r.q.GetEnrollmentByID(ctx, db.GetEnrollmentByIDParams{
		ID:             id,
		OrganizationID: orgID,
	})
}

func (r *repository) ListEnrollmentsByMember(ctx context.Context, memberID uuid.UUID, orgID uuid.UUID) ([]db.ListEnrollmentsByMemberRow, error) {
	return r.q.ListEnrollmentsByMember(ctx, db.ListEnrollmentsByMemberParams{
		MemberID:       memberID,
		OrganizationID: orgID,
	})
}

func (r *repository) ListEnrollmentsByOrganization(ctx context.Context, orgID uuid.UUID) ([]db.ListEnrollmentsByOrganizationRow, error) {
	return r.q.ListEnrollmentsByOrganization(ctx, orgID)
}

func (r *repository) UpdateEnrollmentStatus(ctx context.Context, arg db.UpdateEnrollmentStatusParams) (db.Enrollment, error) {
	return r.q.UpdateEnrollmentStatus(ctx, arg)
}
