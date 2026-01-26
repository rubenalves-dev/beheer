package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/rubenalves-dev/beheer/internal/db"
	"github.com/stretchr/testify/mock"
)

type EnrollmentService struct {
	mock.Mock
}

func (m *EnrollmentService) EnrollMember(ctx context.Context, memberID, modalityID, seasonID, orgID uuid.UUID) (db.Enrollment, error) {
	args := m.Called(ctx, memberID, modalityID, seasonID, orgID)
	return args.Get(0).(db.Enrollment), args.Error(1)
}

func (m *EnrollmentService) GetEnrollment(ctx context.Context, id, orgID uuid.UUID) (db.Enrollment, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.Enrollment), args.Error(1)
}

func (m *EnrollmentService) ListEnrollmentsByMember(ctx context.Context, memberID, orgID uuid.UUID) ([]db.ListEnrollmentsByMemberRow, error) {
	args := m.Called(ctx, memberID, orgID)
	return args.Get(0).([]db.ListEnrollmentsByMemberRow), args.Error(1)
}

func (m *EnrollmentService) ApproveEnrollment(ctx context.Context, id, orgID uuid.UUID) (db.Enrollment, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.Enrollment), args.Error(1)
}

func (m *EnrollmentService) RejectEnrollment(ctx context.Context, id, orgID uuid.UUID) (db.Enrollment, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.Enrollment), args.Error(1)
}
