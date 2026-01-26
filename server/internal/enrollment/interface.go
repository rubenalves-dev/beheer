package enrollment

import (
	"context"

	"github.com/google/uuid"
	"github.com/rubenalves-dev/beheer/internal/db"
)

type Repository interface {
	CreateEnrollment(ctx context.Context, arg db.CreateEnrollmentParams) (db.Enrollment, error)
	GetEnrollmentByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Enrollment, error)
	ListEnrollmentsByMember(ctx context.Context, memberID uuid.UUID, orgID uuid.UUID) ([]db.ListEnrollmentsByMemberRow, error)
	ListEnrollmentsByOrganization(ctx context.Context, orgID uuid.UUID) ([]db.ListEnrollmentsByOrganizationRow, error)
	UpdateEnrollmentStatus(ctx context.Context, arg db.UpdateEnrollmentStatusParams) (db.Enrollment, error)
}

type Service interface {
	EnrollMember(ctx context.Context, memberID, modalityID, seasonID, orgID uuid.UUID) (db.Enrollment, error)
	GetEnrollment(ctx context.Context, id, orgID uuid.UUID) (db.Enrollment, error)
	ListEnrollmentsByMember(ctx context.Context, memberID, orgID uuid.UUID) ([]db.ListEnrollmentsByMemberRow, error)
	ApproveEnrollment(ctx context.Context, id, orgID uuid.UUID) (db.Enrollment, error)
	RejectEnrollment(ctx context.Context, id, orgID uuid.UUID) (db.Enrollment, error)
}
