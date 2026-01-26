package membership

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

func (r *repository) CreateMember(ctx context.Context, arg db.CreateMemberParams) (db.Member, error) {
	return r.q.CreateMember(ctx, arg)
}

func (r *repository) GetMemberByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Member, error) {
	return r.q.GetMemberByID(ctx, db.GetMemberByIDParams{
		ID:             id,
		OrganizationID: orgID,
	})
}

func (r *repository) ListMembers(ctx context.Context, orgID uuid.UUID) ([]db.Member, error) {
	return r.q.ListMembers(ctx, orgID)
}

func (r *repository) UpdateMember(ctx context.Context, arg db.UpdateMemberParams) (db.Member, error) {
	return r.q.UpdateMember(ctx, arg)
}

func (r *repository) ArchiveMember(ctx context.Context, id uuid.UUID, orgID uuid.UUID) error {
	return r.q.ArchiveMember(ctx, db.ArchiveMemberParams{
		ID:             id,
		OrganizationID: orgID,
	})
}

func (r *repository) GetMemberFullProfile(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.GetMemberFullProfileRow, error) {
	return r.q.GetMemberFullProfile(ctx, db.GetMemberFullProfileParams{
		ID:             id,
		OrganizationID: orgID,
	})
}

func (r *repository) UpsertAthlete(ctx context.Context, arg db.UpsertAthleteParams) (db.Athlete, error) {
	return r.q.UpsertAthlete(ctx, arg)
}
