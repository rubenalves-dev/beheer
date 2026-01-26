package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/rubenalves-dev/beheer/internal/db"
	"github.com/rubenalves-dev/beheer/internal/membership"
	"github.com/stretchr/testify/mock"
)

type MembershipService struct {
	mock.Mock
}

func (m *MembershipService) CreateMember(ctx context.Context, params membership.CreateMemberParams) (db.Member, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(db.Member), args.Error(1)
}

func (m *MembershipService) GetMember(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Member, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.Member), args.Error(1)
}

func (m *MembershipService) ListMembers(ctx context.Context, orgID uuid.UUID) ([]db.Member, error) {
	args := m.Called(ctx, orgID)
	return args.Get(0).([]db.Member), args.Error(1)
}

func (m *MembershipService) UpdateMember(ctx context.Context, id uuid.UUID, params membership.CreateMemberParams) (db.Member, error) {
	args := m.Called(ctx, id, params)
	return args.Get(0).(db.Member), args.Error(1)
}

func (m *MembershipService) ArchiveMember(ctx context.Context, id uuid.UUID, orgID uuid.UUID) error {
	args := m.Called(ctx, id, orgID)
	return args.Error(0)
}

func (m *MembershipService) GetFullProfile(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.GetMemberFullProfileRow, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.GetMemberFullProfileRow), args.Error(1)
}
